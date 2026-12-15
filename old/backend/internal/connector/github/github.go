// Package github is the GitHub connector: a trigger fires when a pull request or an issue is opened in a repo.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/connector"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

// DefaultAPIURL is GitHub's own API.
const DefaultAPIURL = "https://api.github.com"

const (
	kind             = "github"
	onPullRequest    = "pull_request"
	onIssue          = "issue"
	requestTimeLimit = 30 * time.Second
	// perPage is the most GitHub lists at once.
	perPage = 100
	webURL  = "https://github.com"
)

var repoName = regexp.MustCompile(`^[\w-]+/[\w.-]+$`)

// A source is where one kind of thing opened in a repo is listed by the API, and where its page is.
type source struct {
	list string
	page string
}

var sources = map[string]source{
	onPullRequest: {list: "pulls", page: "pull"},
	onIssue:       {list: "issues", page: "issues"},
}

// An opened is read for its number, and whether GitHub lists a pull request among the issues, alone: its title, branch and body are whatever the person who opened it wrote, and would reach an agent nobody watches.
type opened struct {
	Number      int       `json:"number"`
	PullRequest *struct{} `json:"pull_request"`
}

func settingsOf(config any) (repo, on string, err error) {
	settings, _ := config.(map[string]any)
	repo, _ = settings["repo"].(string)
	on, _ = settings["on"].(string)
	if !repoName.MatchString(repo) {
		return "", "", apperr.Invalidf("Its github trigger needs a repo written as owner/name, such as SwampPear/brood.")
	}
	if _, known := sources[on]; !known {
		return "", "", apperr.Invalidf("Its github trigger needs on to be %s, for a new pull request, or %s, for a new issue.", onPullRequest, onIssue)
	}
	if len(settings) != 2 {
		return "", "", apperr.Invalidf("Its github trigger takes only repo and on.")
	}
	return repo, on, nil
}

type gitHub struct {
	apiURL string
	client *http.Client
}

func (gitHub) ID() string { return kind }

func (gitHub) Title() string { return "GitHub" }

func (gitHub) CheckTrigger(config any) error {
	_, _, err := settingsOf(config)
	return err
}

func (one gitHub) Check(ctx context.Context, token string) (string, error) {
	var user struct {
		Login string `json:"login"`
	}
	if err := one.get(ctx, token, "/user", &user); err != nil {
		return "", err
	}
	if user.Login == "" {
		return "", apperr.Invalidf("GitHub did not say whose token this is.")
	}
	return user.Login, nil
}

// Poll's cursor is the highest number seen in the repo. GitHub counts pull requests and issues up together, so unlike a created_at, which holds whole seconds of GitHub's clock, a number is after another or it is not.
func (one gitHub) Poll(ctx context.Context, token string, config any, cursor string) ([]agent.Event, string, error) {
	repo, on, err := settingsOf(config)
	if err != nil {
		return nil, "", err
	}
	highest := 0
	if cursor != "" {
		if highest, err = strconv.Atoi(cursor); err != nil {
			return nil, "", err
		}
	}
	newest, err := one.openedSince(ctx, token, "/repos/"+repo+"/"+sources[on].list, highest, cursor == "")
	if err != nil {
		return nil, "", fmt.Errorf("polling %s: %w", repo, err)
	}
	slices.SortFunc(newest, func(a, b opened) int { return a.Number - b.Number })
	events := []agent.Event{}
	for _, one := range newest {
		if one.Number <= highest {
			continue
		}
		highest = one.Number
		if cursor != "" && (on == onPullRequest || one.PullRequest == nil) {
			events = append(events, agent.Event{Kind: kind, Subject: fmt.Sprintf("%s#%d — %s/%s/%s/%d", repo, one.Number, webURL, repo, sources[on].page, one.Number)})
		}
	}
	return events, strconv.Itoa(highest), nil
}

// openedSince lists what was opened, newest first, as far back as the number given or, for a first poll, one page. One opened between two pages moves the rest along, so a number can come twice.
func (one gitHub) openedSince(ctx context.Context, token, list string, number int, isFirstPoll bool) ([]opened, error) {
	all := []opened{}
	for page := 1; ; page++ {
		var listed []opened
		if err := one.get(ctx, token, fmt.Sprintf("%s?state=all&sort=created&direction=desc&per_page=%d&page=%d", list, perPage, page), &listed); err != nil {
			return nil, err
		}
		all = append(all, listed...)
		if isFirstPoll || len(listed) < perPage || slices.ContainsFunc(listed, func(one opened) bool { return one.Number <= number }) {
			return all, nil
		}
	}
}

func (one gitHub) get(ctx context.Context, token, path string, into any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, one.apiURL+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := one.client.Do(request)
	if err != nil {
		return errors.New("GitHub could not be reached.")
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		if json.NewDecoder(response.Body).Decode(into) != nil {
			return errors.New("GitHub's answer could not be read.")
		}
		return nil
	case http.StatusUnauthorized:
		return connector.TokenRefused{Title: gitHub{}.Title()}
	case http.StatusNotFound:
		return apperr.NotFoundf("GitHub has nothing there this token can read.")
	default:
		return fmt.Errorf("GitHub answered with an error, %d.", response.StatusCode)
	}
}

// New is the GitHub connector, reaching the API at the URL given.
func New(apiURL string) connector.Connector {
	return gitHub{apiURL: apiURL, client: &http.Client{Timeout: requestTimeLimit}}
}
