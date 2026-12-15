// Package connector is the outside services an automation's trigger can watch, each reached with a token the person pasted once. A new one is a package that implements Connector, handed to Open when the server starts.
package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
)

const connectionsFile = "connectors.json"

var (
	connectors  []Connector
	userDataDir string
	// changed is told whenever what List, CheckConnected or Failure answers changes, for the page to read them again.
	changed func()
	// mutex holds each change to the file while it reads, changes and writes, so two made at once both land, and guards refused and failures.
	mutex sync.Mutex
	// refused is the connectors whose service did not take the token saved, when it was last asked.
	refused map[string]bool
	// failures is why the latest poll of each trigger failed.
	failures map[polled]string
)

type polled struct {
	id, config string
}

type connection struct {
	Token   string `json:"token"`
	Account string `json:"account"`
}

func connectorOf(id string) (Connector, error) {
	index := slices.IndexFunc(connectors, func(one Connector) bool { return one.ID() == id })
	if index < 0 {
		return nil, apperr.NotFoundf("There is no connector named %s.", id)
	}
	return connectors[index], nil
}

func readConnections() (map[string]connection, error) {
	connections := map[string]connection{}
	file := filepath.Join(userDataDir, connectionsFile)
	body, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return connections, nil
	}
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(body, &connections) != nil || connections == nil {
		return nil, apperr.Invalidf("The connections saved in %s are not a JSON object of connectors.", file)
	}
	return connections, nil
}

// changeConnection changes what is saved for a connector, and forgets how polls went with the token it had.
func changeConnection(id string, change func(connections map[string]connection)) error {
	mutex.Lock()
	err := func() error {
		connections, err := readConnections()
		if err != nil {
			return err
		}
		change(connections)
		return fs.WriteJSON(filepath.Join(userDataDir, connectionsFile), connections)
	}()
	if err == nil {
		delete(refused, id)
		maps.DeleteFunc(failures, func(one polled, _ string) bool { return one.id == id })
	}
	mutex.Unlock()
	if err == nil && changed != nil {
		changed()
	}
	return err
}

// record keeps how a poll went, unless its token was replaced while it was out, which says nothing of the one saved now.
func record(one Connector, config any, token string, failure error) {
	trigger, message := polled{id: one.ID(), config: fmt.Sprint(config)}, ""
	if failure != nil {
		message = failure.Error()
	}
	_, isRefused := errors.AsType[TokenRefused](failure)
	mutex.Lock()
	if saved, err := tokenOf(one); err != nil || saved != token {
		mutex.Unlock()
		return
	}
	isNews := failures[trigger] != message
	if message == "" {
		delete(failures, trigger)
	} else {
		failures[trigger] = message
	}
	if failure == nil || isRefused {
		isNews = isNews || refused[one.ID()] != isRefused
		refused[one.ID()] = isRefused
	}
	mutex.Unlock()
	if isNews && changed != nil {
		changed()
	}
}

func tokenOf(one Connector) (string, error) {
	connections, err := readConnections()
	if err != nil {
		return "", err
	}
	connected, isConnected := connections[one.ID()]
	if !isConnected {
		return "", apperr.Invalidf("%s is not connected: connect it in Settings, under Connectors.", one.Title())
	}
	return connected.Token, nil
}

// TokenRefused is the error of a service, named by its title, that does not take a token.
type TokenRefused struct{ Title string }

func (err TokenRefused) Error() string { return err.Title + " does not take this token." }

func (err TokenRefused) Unwrap() error { return apperr.Invalidf("%s", err.Error()) }

// A Connector is one outside service. Its errors are logged and shown, so they are plain words that never hold the token or anything the service wrote. A token the service does not take is a TokenRefused.
type Connector interface {
	// ID names the connector, and is the kind of its triggers.
	ID() string
	Title() string
	// Check answers the account a token belongs to, refusing one the service does not take.
	Check(ctx context.Context, token string) (account string, err error)
	CheckTrigger(config any) error
	// Poll answers what a trigger is after that came since cursor, oldest first, and the cursor the next poll starts from. A trigger's first poll has an empty cursor and answers no events. Only the service's own order of things goes in a cursor, never this machine's clock.
	// An event's subject reaches agents nobody watches, so it holds nothing a stranger to the project could have written.
	Poll(ctx context.Context, token string, config any, cursor string) (events []agent.Event, next string, err error)
}

// Listed is a connector as the page shows it, its account empty when it is not connected.
type Listed struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Account string `json:"account"`
	// Problem is why the connection no longer works, and left out while it does.
	Problem string `json:"problem,omitempty"`
}

// Open sets the connectors brood has, the user data directory their tokens are kept in, and who is told when a connection or how its polls go changes.
func Open(dir string, tellChanged func(), all ...Connector) {
	userDataDir, changed, connectors = dir, tellChanged, all
	refused, failures = map[string]bool{}, map[polled]string{}
}

// Kinds is the kind of trigger each connector adds.
func Kinds() []string {
	kinds := []string{}
	for _, one := range connectors {
		kinds = append(kinds, one.ID())
	}
	return kinds
}

// ConnectedKinds is the kind of trigger of each connector that is connected.
func ConnectedKinds() ([]string, error) {
	connections, err := readConnections()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(Kinds(), func(kind string) bool {
		_, isConnected := connections[kind]
		return !isConnected
	}), nil
}

// List is every connector, with the account of each one connected.
func List() ([]Listed, error) {
	mutex.Lock()
	defer mutex.Unlock()
	connections, err := readConnections()
	if err != nil {
		return nil, err
	}
	listed := []Listed{}
	for _, one := range connectors {
		problem := ""
		if refused[one.ID()] {
			problem = fmt.Sprintf("%s no longer takes this token: paste a new one.", one.Title())
		}
		listed = append(listed, Listed{ID: one.ID(), Title: one.Title(), Account: connections[one.ID()].Account, Problem: problem})
	}
	return listed, nil
}

// Connect saves a token once its service takes it, with the account it belongs to.
func Connect(ctx context.Context, id, token string) (Listed, error) {
	one, err := connectorOf(id)
	if err != nil {
		return Listed{}, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return Listed{}, apperr.Invalidf("Paste a token to connect %s.", one.Title())
	}
	account, err := one.Check(ctx, token)
	if err != nil {
		return Listed{}, err
	}
	err = changeConnection(id, func(connections map[string]connection) { connections[id] = connection{Token: token, Account: account} })
	return Listed{ID: id, Title: one.Title(), Account: account}, err
}

// Disconnect forgets a connector's token.
func Disconnect(id string) error {
	if _, err := connectorOf(id); err != nil {
		return err
	}
	return changeConnection(id, func(connections map[string]connection) { delete(connections, id) })
}

// CheckTrigger says whether a trigger has settings its connector takes, connected or not.
func CheckTrigger(id string, config any) error {
	one, err := connectorOf(id)
	if err != nil {
		return err
	}
	return one.CheckTrigger(config)
}

// CheckConnected says whether a connector is connected.
func CheckConnected(id string) error {
	one, err := connectorOf(id)
	if err != nil {
		return err
	}
	_, err = tokenOf(one)
	return err
}

// Failure is why the latest poll of a trigger failed, and empty when it did not.
func Failure(id string, config any) string {
	mutex.Lock()
	defer mutex.Unlock()
	return failures[polled{id: id, config: fmt.Sprint(config)}]
}

// Poll asks a trigger's connector what came since cursor, with the token saved for it, and keeps how that went for Failure and List.
func Poll(ctx context.Context, id string, config any, cursor string) ([]agent.Event, string, error) {
	one, err := connectorOf(id)
	if err != nil {
		return nil, "", err
	}
	token, err := tokenOf(one)
	if err != nil {
		return nil, "", err
	}
	events, next, err := one.Poll(ctx, token, config, cursor)
	if ctx.Err() == nil {
		record(one, config, token, err)
	}
	return events, next, err
}
