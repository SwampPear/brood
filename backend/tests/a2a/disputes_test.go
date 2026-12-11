package a2a_test

import (
	. "github.com/SwampPear/brood/backend/internal/a2a"

	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write the golden dispute from what the broker writes now")

func raise(t *testing.T, seat Seat, title, position string, parties ...string) string {
	t.Helper()
	said := ok(t)(seat.RaiseDispute(title, position, parties, []string{"notes/sync.md"}))
	return strings.TrimSuffix(strings.Fields(said)[1], ",")
}

func (held *terminalAgents) disputeFile(id string) string {
	held.t.Helper()
	body, err := os.ReadFile(filepath.Join(held.dir, DisputesFolder, id+".md"))
	if err != nil {
		held.t.Fatal(err)
	}
	return string(body)
}

func TestADisputeIsRaisedArguedAndRuledInItsFile(t *testing.T) {
	held := newTerminalAgents(t)
	mother, codex, muse := held.mother("m0"), held.open("a1", "codex"), held.open("b2", "muse")

	id := raise(t, codex, "Who owns notes/sync.md?", "I wrote it first.\n\n## My notes\n\nsee the log", "b2")
	today := time.Now().Format("2006-01-02")
	if id != today+"-who-owns-notes-sync-md" {
		t.Errorf("got id %q", id)
	}
	if got := inbox(t, muse); !strings.Contains(got, "dispute "+id+"] from codex#2:\nWho owns notes/sync.md?\nparties: codex#2, muse#3\nfile: a2a/disputes/"+id+".md") {
		t.Errorf("the other party was not told: %q", got)
	}
	if got := inbox(t, mother); !strings.Contains(got, "dispute "+id+"]") {
		t.Errorf("mother was not told: %q", got)
	}

	ok(t)(muse.AddPosition(id, "I rewrote all of it yesterday."))
	if got := inbox(t, mother); !strings.Contains(got, "position "+id+"] from muse#3:\nI rewrote all of it yesterday.") {
		t.Errorf("mother was not told of the position: %q", got)
	}
	ok(t)(mother.Rule(id, "Muse owns it; codex sends changes to muse.", "Muse's rewrite is the file as it stands."))
	for _, seat := range []Seat{codex, muse} {
		if got := inbox(t, seat); !strings.Contains(got, "ruling "+id+"] from claude#1:\nMuse owns it; codex sends changes to muse.\n\nReasoning: Muse's rewrite") {
			t.Errorf("a party missed the ruling: %q", got)
		}
	}

	said := strings.ReplaceAll(held.disputeFile(id), today, "DATE")
	golden := filepath.Join("testdata", "ruled.md")
	if *update {
		os.MkdirAll("testdata", 0o755)
		os.WriteFile(golden, []byte(said), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if said != string(want) {
		t.Errorf("%s differs from what the broker wrote; run go test ./tests/a2a -update and read the diff.\ngot:\n%s", golden, said)
	}

	_, err := muse.AddPosition(id, "one more thing")
	refused(t, "", err, "is ruled already")
	_, err = mother.Rule(id, "again", "")
	refused(t, "", err, "is ruled already, by m0")
}

func TestADisputeReadsBackFromItsFileAsItWasWritten(t *testing.T) {
	held := newTerminalAgents(t)
	held.mother("m0")
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	id := raise(t, codex, "Rename the module", "# Why\n## Ruling\nit reads better", "b2")

	disputes, err := Disputes(held.dir)
	if err != nil || len(disputes) != 1 {
		t.Fatalf("got %v, %v", disputes, err)
	}
	dispute := disputes[0]
	if dispute.ID != id || dispute.State != Open || dispute.RaisedBy != "a1" || strings.Join(dispute.Parties, " ") != "a1 b2" || strings.Join(dispute.About, " ") != "notes/sync.md" {
		t.Errorf("got %+v", dispute)
	}
	if len(dispute.Positions) != 1 || dispute.Positions[0].Text != "# Why\n#### Ruling\nit reads better" {
		t.Errorf("a heading in a position escaped it: %+v", dispute.Positions)
	}
	if again, _ := ParseDispute(dispute.Path, dispute.Markdown()); again.Markdown() != dispute.Markdown() {
		t.Errorf("writing it again changed it:\n%s", again.Markdown())
	}
}

func TestOnlyAPartyFilesAPositionAndADisputeNeedsAnotherParty(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse, claude := held.open("a1", "codex"), held.open("b2", "muse"), held.open("c3", "claude")
	_, err := codex.RaiseDispute("alone", "me", nil, nil)
	refused(t, "", err, "Name at least one other agent")
	_, err = codex.RaiseDispute("ghost", "me", []string{"zz"}, nil)
	refused(t, "", err, "There is no agent zz")

	id := raise(t, codex, "sync", "mine", "b2")
	_, err = claude.AddPosition(id, "mine too")
	refused(t, "", err, "You are not a party to "+id)
	ok(t)(muse.AddPosition(id, "first"))
	ok(t)(muse.AddPosition(id, "second thoughts"))
	if file := held.disputeFile(id); strings.Contains(file, "first") || strings.Count(file, "## Position: b2") != 1 {
		t.Errorf("the position was not replaced:\n%s", file)
	}
}

func TestAnEscalatedDisputeRuledInItsFileReachesThePartiesAndMother(t *testing.T) {
	held := newTerminalAgents(t)
	mother, codex, muse := held.mother("m0"), held.open("a1", "codex"), held.open("b2", "muse")
	id := raise(t, codex, "Ship on Friday?", "yes", "b2")
	inbox(t, mother)

	ok(t)(mother.Escalate(id, "Is Friday's release the person's call?"))
	if got := inbox(t, muse); !strings.Contains(got, "escalated "+id+"] from claude#1:\nMother handed this to the person: Is Friday's release") {
		t.Errorf("got %q", got)
	}
	inbox(t, codex)
	file := held.disputeFile(id)
	if !strings.Contains(file, "state: escalated") || !strings.Contains(file, "## Question\n\nIs Friday's release the person's call?") || !strings.HasSuffix(file, "## Ruling\n\n\n") {
		t.Fatalf("got:\n%s", file)
	}

	held.broker.SettlePersonsRulings()
	if got := inbox(t, codex); got != "Nothing new." {
		t.Errorf("an empty ruling went out: %q", got)
	}
	path := filepath.Join(held.dir, DisputesFolder, id+".md")
	typing := strings.Replace(file, "## Ruling\n\n", "## Ruling\n\nNot this", 1)
	os.WriteFile(path, []byte(typing), 0o644)
	held.broker.SettlePersonsRulings()
	if got := inbox(t, codex); got != "Nothing new." {
		t.Errorf("a ruling still being typed went out: %q", got)
	}

	finished := strings.Replace(file, "## Ruling\n\n", "## Ruling\n\nNot this Friday.\n\n## Why\n\nThe freeze.\n", 1)
	finished = strings.Replace(finished, "state: escalated", "state: ruled", 1)
	finished = strings.Replace(finished, "# Ship on Friday?\n", "# Ship on Friday?\n\nAsked Dana about this.\n", 1)
	os.WriteFile(path, []byte(finished), 0o644)
	held.broker.SettlePersonsRulings()
	for _, seat := range []Seat{codex, muse, mother} {
		if got := inbox(t, seat); !strings.Contains(got, "ruling "+id+"] from the person:\nNot this Friday.\n\n## Why\n\nThe freeze.") {
			t.Errorf("got %q", got)
		}
	}
	if file := held.disputeFile(id); !strings.Contains(file, "ruled by: the person") || !strings.Contains(file, "Is Friday's release the person's call?") || !strings.Contains(file, "Asked Dana about this.") || !strings.Contains(file, "## Why\n\nThe freeze.") {
		t.Errorf("the person's own text was not kept:\n%s", file)
	}
	held.broker.SettlePersonsRulings()
	if got := inbox(t, codex); got != "Nothing new." {
		t.Errorf("the ruling went out twice: %q", got)
	}
}

func TestDisputesAreListedYoursFirst(t *testing.T) {
	held := newTerminalAgents(t)
	codex, muse, claude := held.open("a1", "codex"), held.open("b2", "muse"), held.open("c3", "claude")
	raise(t, codex, "first", "x", "b2")
	raise(t, muse, "second", "y", "a1")
	raise(t, claude, "third", "z", "b2")

	listed := ok(t)(codex.Disputes(""))
	if strings.Index(listed, "# third") < strings.Index(listed, "# first") || strings.Index(listed, "# third") < strings.Index(listed, "# second") {
		t.Errorf("codex's came after another's:\n%s", listed)
	}
	if listed := ok(t)(codex.Disputes("ruled")); listed != "No disputes." {
		t.Errorf("got %q", listed)
	}
}

func TestAnAboutCannotWriteIntoTheHeader(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	for _, about := range []string{"x\nstate: ruled", "a.md, b.md", "x\n---\n"} {
		_, err := codex.RaiseDispute("sync", "mine", []string{"b2"}, []string{about})
		refused(t, "", err, "with no comma or line break")
	}
	if disputes, _ := Disputes(held.dir); len(disputes) != 0 {
		t.Errorf("a refused dispute was written: %+v", disputes)
	}
}

func TestADisputeWhoseIdIsNotItsFileNameIsPassedOver(t *testing.T) {
	held := newTerminalAgents(t)
	codex := held.open("a1", "codex")
	held.open("b2", "muse")
	id := raise(t, codex, "sync", "mine", "b2")
	file := held.disputeFile(id)
	os.WriteFile(filepath.Join(held.dir, DisputesFolder, "copied.md"), []byte(strings.Replace(file, "id: "+id, "id: ../../elsewhere", 1)), 0o644)
	disputes, err := Disputes(held.dir)
	if err != nil || len(disputes) != 1 || disputes[0].ID != id {
		t.Errorf("got %+v, %v", disputes, err)
	}
	_, err = codex.AddPosition("copied", "x")
	refused(t, "", err, "a dispute's id is its file's name")
}
