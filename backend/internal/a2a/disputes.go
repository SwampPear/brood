package a2a

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

// DisputesFolder is where a project keeps its disputes, among its own notes, so the person reads them like any note and rules on one by writing in it.
const DisputesFolder = "a2a/disputes"

type State string

const (
	Open          State = "open"
	EscalatedTo   State = "escalated"
	Ruled         State = "ruled"
	thePerson           = "the person"
	rulingHeading       = "## Ruling"
)

type Stance struct {
	By   string `json:"by"`
	Text string `json:"text"`
}

// Dispute is A2A's task: open until mother rules, or escalated until the person does. Its file is the dispute, read back every time.
type Dispute struct {
	ID        string   `json:"id"`
	Path      string   `json:"path"`
	Title     string   `json:"title"`
	State     State    `json:"state"`
	RaisedBy  string   `json:"raisedBy"`
	Parties   []string `json:"parties"`
	About     []string `json:"about"`
	Positions []Stance `json:"positions"`
	Question  string   `json:"question,omitempty"`
	Ruling    string   `json:"ruling,omitempty"`
	Reasoning string   `json:"reasoning,omitempty"`
	RuledBy   string   `json:"ruledBy,omitempty"`
	// Notes is whatever the person wrote between the title and the first section, kept as it is.
	Notes string `json:"notes,omitempty"`
}

const askThePerson = "_Write your ruling under the Ruling heading below. When it is finished, change `state: escalated` to `state: ruled` at the top and save: brood hands it to every party then, and not before._"

// isSection is whether a line opens one of the sections brood reads; any other heading, the person's own included, is text of the section it is in.
func isSection(line string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, "## Position: ") || line == "## Question" || line == rulingHeading || line == "## Reasoning"
}

// demoted pushes a line of an agent's text that would open one of brood's sections two levels down, so nothing it wrote can end its section, and a file written again comes out the same.
func demoted(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for at, line := range lines {
		if isSection(line) {
			lines[at] = "##" + line
		}
	}
	return strings.Join(lines, "\n")
}

func (dispute Dispute) Markdown() string {
	var said strings.Builder
	said.WriteString("---\n")
	for _, field := range [][2]string{
		{"id", dispute.ID},
		{"state", string(dispute.State)},
		{"raised by", dispute.RaisedBy},
		{"parties", strings.Join(dispute.Parties, ", ")},
		{"about", strings.Join(dispute.About, ", ")},
		{"ruled by", dispute.RuledBy},
	} {
		said.WriteString(strings.TrimRight(field[0]+": "+oneLine(field[1]), " ") + "\n")
	}
	said.WriteString("---\n\n# " + dispute.Title + "\n")
	if dispute.Notes != "" {
		said.WriteString("\n" + demoted(dispute.Notes) + "\n")
	}
	for _, stance := range dispute.Positions {
		said.WriteString("\n## Position: " + stance.By + "\n\n" + demoted(stance.Text) + "\n")
	}
	if dispute.Question != "" {
		said.WriteString("\n## Question\n\n" + demoted(dispute.Question) + "\n")
	}
	if dispute.State == EscalatedTo {
		said.WriteString("\n" + askThePerson + "\n")
	}
	if dispute.Ruling != "" || dispute.State == EscalatedTo {
		said.WriteString("\n" + rulingHeading + "\n\n" + demoted(dispute.Ruling) + "\n")
	}
	if dispute.Reasoning != "" {
		said.WriteString("\n## Reasoning\n\n" + demoted(dispute.Reasoning) + "\n")
	}
	return said.String()
}

// oneLine keeps a value on its header line, so nothing in it can add a field or end the block.
func oneLine(value string) string { return strings.Join(strings.Fields(value), " ") }

func listOf(value string) []string {
	items := []string{}
	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// ParseDispute reads a dispute back from its file, the person's ruling included. Only brood's own headings start a section, so a heading the person writes stays in the section it is in, and the file comes back out of Markdown with nothing lost.
func ParseDispute(path, text string) (Dispute, error) {
	head, body, found := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	if !strings.HasPrefix(text, "---\n") || !found {
		return Dispute{}, fmt.Errorf("%s does not open with a dispute's --- block", path)
	}
	dispute := Dispute{Path: path, Parties: []string{}, About: []string{}, Positions: []Stance{}}
	for line := range strings.SplitSeq(head, "\n") {
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "id":
			dispute.ID = value
		case "state":
			dispute.State = State(value)
		case "raised by":
			dispute.RaisedBy = value
		case "parties":
			dispute.Parties = listOf(value)
		case "about":
			dispute.About = listOf(value)
		case "ruled by":
			dispute.RuledBy = value
		}
	}
	heading, section := "", []string{}
	flush := func() {
		text := strings.TrimSpace(strings.Join(section, "\n"))
		switch {
		case strings.HasPrefix(heading, "## Position: "):
			dispute.Positions = append(dispute.Positions, Stance{By: strings.TrimPrefix(heading, "## Position: "), Text: text})
		case heading == "## Question":
			dispute.Question = strings.TrimSpace(strings.TrimSuffix(text, askThePerson))
		case heading == rulingHeading:
			dispute.Ruling = text
		case heading == "## Reasoning":
			dispute.Reasoning = text
		default:
			dispute.Notes = text
		}
	}
	for line := range strings.SplitSeq(body, "\n") {
		switch {
		case strings.HasPrefix(line, "# ") && dispute.Title == "":
			dispute.Title = strings.TrimPrefix(line, "# ")
		case isSection(line):
			flush()
			heading, section = strings.TrimSpace(line), nil
		default:
			section = append(section, line)
		}
	}
	flush()
	if dispute.ID == "" || !slices.Contains([]State{Open, EscalatedTo, Ruled}, dispute.State) {
		return Dispute{}, fmt.Errorf("%s names no dispute id or no state brood knows", path)
	}
	return dispute, nil
}

// Disputes is every dispute a project keeps, newest first; a file that does not read as one is passed over.
func Disputes(projectDir string) ([]Dispute, error) {
	found, err := os.ReadDir(filepath.Join(projectDir, DisputesFolder))
	if errors.Is(err, fs.ErrNotExist) {
		return []Dispute{}, nil
	}
	if err != nil {
		return nil, err
	}
	disputes := []Dispute{}
	for _, item := range slices.Backward(found) {
		if item.IsDir() || filepath.Ext(item.Name()) != ".md" {
			continue
		}
		dispute, err := readDispute(projectDir, strings.TrimSuffix(item.Name(), ".md"))
		if err == nil {
			disputes = append(disputes, dispute)
		}
	}
	return disputes, nil
}

func disputePath(id string) string { return DisputesFolder + "/" + id + ".md" }

func readDispute(projectDir, id string) (Dispute, error) {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.HasPrefix(id, ".") {
		return Dispute{}, apperr.NotFoundf("There is no dispute %s.", id)
	}
	path := disputePath(id)
	body, err := os.ReadFile(filepath.Join(projectDir, path))
	if errors.Is(err, fs.ErrNotExist) {
		return Dispute{}, apperr.NotFoundf("There is no dispute %s.", id)
	}
	if err != nil {
		return Dispute{}, err
	}
	dispute, err := ParseDispute(path, string(body))
	if err == nil && dispute.ID != id {
		return Dispute{}, fmt.Errorf("%s names itself %s; a dispute's id is its file's name", path, dispute.ID)
	}
	return dispute, err
}

func writeDispute(projectDir string, dispute Dispute) error {
	file := filepath.Join(projectDir, disputePath(dispute.ID))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(dispute.Markdown()), 0o644)
}

func slug(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !('a' <= r && r <= 'z' || '0' <= r && r <= '9') })
	said := strings.Join(words, "-")
	if len(said) > 48 {
		said = strings.TrimRight(said[:48], "-")
	}
	if said == "" {
		return "dispute"
	}
	return said
}

func (broker *Broker) newDisputeID(projectDir, title string) string {
	base := broker.now().Format("2006-01-02") + "-" + slug(title)
	id := base
	for n := 2; ; n++ {
		if _, err := os.Stat(filepath.Join(projectDir, disputePath(id))); errors.Is(err, fs.ErrNotExist) {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
}

// namesOf is each card id by the name its agent goes by, and as the id when its shell has gone. Takes the mutex.
func (broker *Broker) namesOf(dir string, ids []string) []string {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if one := broker.byID(dir, id); one != nil {
			names = append(names, one.Name())
		} else {
			names = append(names, id)
		}
	}
	return names
}

// tell delivers an entry to each card named that is still here, and to mother when it is told too and not among them. Takes the mutex.
func (broker *Broker) tell(dir string, ids []string, toMother bool, entry Entry) {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	for _, id := range ids {
		if one := broker.byID(dir, id); one != nil {
			broker.deliver(one, entry)
		}
	}
	if mother := broker.motherOf(dir); toMother && mother != nil && mother.ID != entry.From && !slices.Contains(ids, mother.ID) {
		broker.deliver(mother, entry)
	}
}

// card is the caller's card as it stands, for work done outside the mutex.
func (seat Seat) card(mustBeMother bool) (Card, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	one, err := seat.caller()
	if err == nil && mustBeMother {
		one, err = seat.asMother()
	}
	if err != nil {
		return Card{}, err
	}
	return one.Card, nil
}

func without(ids []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(other string) bool { return other == id })
}

// RaiseDispute opens a dispute between the caller and the parties named, files the caller's position, and tells mother and the parties. Mother raising one is not a party to it.
func (seat Seat) RaiseDispute(title, position string, parties, about []string) (string, error) {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(position) == "" {
		return "", apperr.Invalidf("A dispute needs a title and your position.")
	}
	about = slices.DeleteFunc(slices.Clone(about), func(item string) bool { return strings.TrimSpace(item) == "" })
	for _, item := range about {
		if strings.ContainsAny(item, ",\r\n") {
			return "", apperr.Invalidf("Each about is one doc path or repo:branch, with no comma or line break: %q", item)
		}
	}
	seat.broker.disputes.Lock()
	defer seat.broker.disputes.Unlock()
	one, named, err := seat.parties(parties)
	if err != nil {
		return "", err
	}
	id := seat.broker.newDisputeID(one.Dir, title)
	dispute := Dispute{
		ID:        id,
		Path:      disputePath(id),
		Title:     strings.TrimSpace(strings.ReplaceAll(title, "\n", " ")),
		State:     Open,
		RaisedBy:  one.ID,
		Parties:   named,
		About:     about,
		Positions: []Stance{{By: one.ID, Text: position}},
	}
	if err := writeDispute(one.Dir, dispute); err != nil {
		return "", err
	}
	seat.broker.tell(one.Dir, without(named, one.ID), true, Entry{Kind: Raised, Dispute: dispute.ID, From: one.ID, FromName: one.Name(), Text: dispute.Title + "\nparties: " + strings.Join(seat.broker.namesOf(one.Dir, named), ", ") + "\nfile: " + dispute.Path})
	return "raised " + dispute.ID + ", kept in " + dispute.Path, nil
}

// parties is the caller and the parties to a dispute it raises: each named agent must be here, and the caller is one unless it is mother.
func (seat Seat) parties(ids []string) (Card, []string, error) {
	seat.broker.mutex.Lock()
	defer seat.broker.mutex.Unlock()
	one, err := seat.caller()
	if err != nil {
		return Card{}, nil, err
	}
	named := []string{}
	for _, id := range ids {
		party := seat.broker.byID(one.Dir, id)
		if party == nil {
			return Card{}, nil, apperr.NotFoundf("There is no agent %s in this project; a2a_agents lists who is.", id)
		}
		if party.ID == one.ID || slices.Contains(named, party.ID) {
			continue
		}
		named = append(named, party.ID)
	}
	if len(named) == 0 {
		return Card{}, nil, apperr.Invalidf("Name at least one other agent the dispute is with.")
	}
	if one.Role != Mother {
		named = append([]string{one.ID}, named...)
	}
	return one.Card, named, nil
}

// AddPosition files or replaces a party's position on a dispute not yet ruled, and tells mother.
func (seat Seat) AddPosition(id, text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", apperr.Invalidf("Say something: the position is empty.")
	}
	seat.broker.disputes.Lock()
	defer seat.broker.disputes.Unlock()
	one, err := seat.card(false)
	if err != nil {
		return "", err
	}
	dispute, err := readDispute(one.Dir, id)
	if err != nil {
		return "", err
	}
	if !slices.Contains(dispute.Parties, one.ID) {
		return "", apperr.Invalidf("You are not a party to %s.", id)
	}
	if dispute.State == Ruled {
		return "", apperr.Invalidf("%s is ruled already: %s", id, dispute.Ruling)
	}
	at := slices.IndexFunc(dispute.Positions, func(stance Stance) bool { return stance.By == one.ID })
	if at < 0 {
		dispute.Positions = append(dispute.Positions, Stance{By: one.ID, Text: text})
	} else {
		dispute.Positions[at].Text = text
	}
	if err := writeDispute(one.Dir, dispute); err != nil {
		return "", err
	}
	seat.broker.tell(one.Dir, nil, true, Entry{Kind: Position, Dispute: id, From: one.ID, FromName: one.Name(), Text: text})
	return "filed your position on " + id, nil
}

// Disputes lists the project's disputes, the caller's first, as text for an agent.
func (seat Seat) Disputes(state string) (string, error) {
	seat.broker.disputes.Lock()
	defer seat.broker.disputes.Unlock()
	one, err := seat.card(false)
	if err != nil {
		return "", err
	}
	seat.broker.settlePersonsRulings(one.Dir)
	disputes, err := Disputes(one.Dir)
	if err != nil {
		return "", err
	}
	if state != "" {
		disputes = slices.DeleteFunc(disputes, func(dispute Dispute) bool { return string(dispute.State) != state })
	}
	slices.SortStableFunc(disputes, func(a, b Dispute) int {
		mineA, mineB := slices.Contains(a.Parties, one.ID), slices.Contains(b.Parties, one.ID)
		switch {
		case mineA && !mineB:
			return -1
		case mineB && !mineA:
			return 1
		}
		return 0
	})
	if len(disputes) == 0 {
		return "No disputes.", nil
	}
	said := []string{}
	for _, dispute := range disputes {
		said = append(said, dispute.Markdown())
	}
	return strings.Join(said, "\n\n"), nil
}

// Rule settles a dispute, open or escalated, and hands the ruling to every party.
func (seat Seat) Rule(id, ruling, reasoning string) (string, error) {
	if strings.TrimSpace(ruling) == "" {
		return "", apperr.Invalidf("Say what the ruling is.")
	}
	seat.broker.disputes.Lock()
	defer seat.broker.disputes.Unlock()
	mother, err := seat.card(true)
	if err != nil {
		return "", err
	}
	dispute, err := readDispute(mother.Dir, id)
	if err != nil {
		return "", err
	}
	if dispute.State == Ruled {
		return "", apperr.Invalidf("%s is ruled already, by %s.", id, dispute.RuledBy)
	}
	dispute.State, dispute.Ruling, dispute.Reasoning, dispute.RuledBy = Ruled, ruling, reasoning, mother.ID
	if err := writeDispute(mother.Dir, dispute); err != nil {
		return "", err
	}
	seat.broker.tell(mother.Dir, dispute.Parties, false, Entry{Kind: Ruling, Dispute: id, From: mother.ID, FromName: mother.Name(), Text: ruling + "\n\nReasoning: " + reasoning})
	return "ruled on " + id + " and told " + strings.Join(seat.broker.namesOf(mother.Dir, dispute.Parties), ", "), nil
}

// Escalate hands an open dispute to the person, who rules on it in its file.
func (seat Seat) Escalate(id, question string) (string, error) {
	if strings.TrimSpace(question) == "" {
		return "", apperr.Invalidf("Say what the person is to decide.")
	}
	seat.broker.disputes.Lock()
	defer seat.broker.disputes.Unlock()
	mother, err := seat.card(true)
	if err != nil {
		return "", err
	}
	dispute, err := readDispute(mother.Dir, id)
	if err != nil {
		return "", err
	}
	if dispute.State != Open {
		return "", apperr.Invalidf("%s is %s already.", id, dispute.State)
	}
	dispute.State, dispute.Question = EscalatedTo, question
	if err := writeDispute(mother.Dir, dispute); err != nil {
		return "", err
	}
	seat.broker.tell(mother.Dir, dispute.Parties, false, Entry{Kind: Escalated, Dispute: id, From: mother.ID, FromName: mother.Name(), Text: "Mother handed this to the person: " + question})
	return "escalated " + id + "; the person rules in " + dispute.Path, nil
}

// SettlePersonsRulings looks in every project with a live agent for a dispute the person has marked ruled, notes that they ruled it, and hands the ruling to its parties and mother. A ruling being written is left alone until its state says it is finished, since the editor saves as the person types.
func (broker *Broker) SettlePersonsRulings() {
	broker.mutex.Lock()
	dirs := []string{}
	for token := range broker.byToken {
		if one := broker.live(token); one != nil && one.inA2A() && !slices.Contains(dirs, one.Dir) {
			dirs = append(dirs, one.Dir)
		}
	}
	broker.mutex.Unlock()
	broker.disputes.Lock()
	defer broker.disputes.Unlock()
	for _, dir := range dirs {
		broker.settlePersonsRulings(dir)
	}
}

// settlePersonsRulings is SettlePersonsRulings for one project. Called with disputes held.
func (broker *Broker) settlePersonsRulings(dir string) {
	disputes, err := Disputes(dir)
	if err != nil {
		return
	}
	for _, dispute := range disputes {
		if dispute.State != Ruled || dispute.RuledBy != "" {
			continue
		}
		dispute.RuledBy = thePerson
		if writeDispute(dir, dispute) != nil {
			continue
		}
		ruling := dispute.Ruling
		if ruling == "" {
			ruling = "The person marked it ruled without writing a ruling."
		}
		broker.tell(dir, dispute.Parties, true, Entry{Kind: Ruling, Dispute: dispute.ID, From: thePerson, Text: ruling})
	}
}
