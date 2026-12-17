package connector_test

import (
	. "github.com/SwampPear/brood/backend/internal/connector"

	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

// fakeConnector polls with the error in failure, after doing what is in during.
type fakeConnector struct {
	failure error
	during  func()
}

func (fakeConnector) ID() string    { return "fake" }
func (fakeConnector) Title() string { return "Fake" }

func (fakeConnector) Check(_ context.Context, token string) (string, error) {
	if token != "good-token" {
		return "", apperr.Invalidf("Fake does not take this token.")
	}
	return "tester", nil
}

func (fakeConnector) CheckTrigger(config any) error {
	if config != "valid" {
		return apperr.Invalidf("Its fake trigger is not valid.")
	}
	return nil
}

func (fake fakeConnector) Poll(_ context.Context, token string, _ any, cursor string) ([]agent.Event, string, error) {
	if fake.during != nil {
		fake.during()
	}
	if fake.failure != nil {
		return nil, "", fake.failure
	}
	return []agent.Event{{Kind: "fake", Subject: token}}, cursor + "1", nil
}

func openFake(t *testing.T) (file string) {
	t.Helper()
	dir := t.TempDir()
	Open(dir, nil, fakeConnector{})
	return filepath.Join(dir, "connectors.json")
}

func accountOf(t *testing.T) string {
	t.Helper()
	listed, err := List()
	if err != nil || len(listed) != 1 || listed[0].ID != "fake" || listed[0].Title != "Fake" {
		t.Fatalf("listed %+v, %v", listed, err)
	}
	return listed[0].Account
}

func TestConnectingSavesTheTokenWithItsAccountAndDisconnectingForgetsIt(t *testing.T) {
	file := openFake(t)
	if account := accountOf(t); account != "" {
		t.Errorf("%s is connected before any token", account)
	}
	if connected, err := Connect(t.Context(), "fake", " good-token\n"); err != nil || connected.Account != "tester" {
		t.Fatalf("connected as %+v, %v", connected, err)
	}
	if account := accountOf(t); account != "tester" {
		t.Errorf("listed as %q", account)
	}
	events, cursor, err := Poll(t.Context(), "fake", "valid", "1")
	if err != nil || cursor != "11" || len(events) != 1 || events[0].Subject != "good-token" {
		t.Errorf("polled %+v, %q, %v", events, cursor, err)
	}
	if err := Disconnect("fake"); err != nil {
		t.Fatal(err)
	}
	if body, _ := os.ReadFile(file); strings.Contains(string(body), "good-token") || accountOf(t) != "" {
		t.Errorf("the token outlived its connection: %s", body)
	}
}

func TestTheTokenFileIsThePersonsAloneEvenWhereOneAnybodyCouldReadStood(t *testing.T) {
	file := openFake(t)
	if err := os.WriteFile(file, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Connect(t.Context(), "fake", "good-token"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file is %v, %v", info.Mode(), err)
	}
}

func TestATokenRefusedIsNotSavedAndLeavesTheOneBefore(t *testing.T) {
	openFake(t)
	if _, err := Connect(t.Context(), "fake", "good-token"); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"", "  ", "bad-token"} {
		if _, err := Connect(t.Context(), "fake", token); err == nil || strings.Contains(err.Error(), "bad-token") {
			t.Errorf("%q answered %v", token, err)
		}
	}
	if account := accountOf(t); account != "tester" {
		t.Errorf("listed as %q", account)
	}
}

func TestAFileThatDoesNotReadIsRefusedWithoutWhatItHolds(t *testing.T) {
	file := openFake(t)
	if err := os.WriteFile(file, []byte(`{"fake": "good-token"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := List(); err == nil || strings.Contains(err.Error(), "good-token") {
		t.Errorf("listing answered %v", err)
	}
}

func TestATriggerIsCheckedByItsConnectorWhetherItIsConnectedOrNot(t *testing.T) {
	openFake(t)
	if err := CheckTrigger("fake", "wrong"); err == nil || err.Error() != "Its fake trigger is not valid." {
		t.Errorf("a wrong trigger answered %v", err)
	}
	if err := CheckTrigger("fake", "valid"); err != nil {
		t.Errorf("a trigger not connected answered %v", err)
	}
	if err := CheckConnected("fake"); err == nil || err.Error() != "Fake is not connected: connect it in Settings, under Connectors." {
		t.Errorf("a connector not connected answered %v", err)
	}
	if _, err := Connect(t.Context(), "fake", "good-token"); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(CheckTrigger("fake", "valid"), CheckConnected("fake")); err != nil {
		t.Errorf("a connected trigger answered %v", err)
	}
}

func TestAConnectorThatIsNotThereIsNotFound(t *testing.T) {
	openFake(t)
	_, connectErr := Connect(t.Context(), "missing", "good-token")
	for _, err := range []error{connectErr, Disconnect("missing")} {
		if refusal, isOne := errors.AsType[*apperr.Error](err); !isOne || refusal.Kind != apperr.NotFound {
			t.Errorf("answered %v", err)
		}
	}
}

func TestAFailedPollIsKeptUntilOneWorksOrTheTokenIsReplacedAndEachChangeIsTold(t *testing.T) {
	fake, told := &fakeConnector{}, 0
	Open(t.TempDir(), func() { told++ }, fake)
	connect := func() {
		if _, err := Connect(t.Context(), "fake", "good-token"); err != nil {
			t.Fatal(err)
		}
	}
	after := func(failure error) {
		fake.failure = failure
		Poll(t.Context(), "fake", "valid", "1")
	}
	expect := func(when, failure, problem string, times int) {
		t.Helper()
		listed, err := List()
		if err != nil || Failure("fake", "valid") != failure || listed[0].Problem != problem || told != times {
			t.Errorf("%s: failure %q, listed %+v, told %d times, %v", when, Failure("fake", "valid"), listed, told, err)
		}
	}
	const refusal, problem = "Fake does not take this token.", "Fake no longer takes this token: paste a new one."
	connect()
	expect("connected", "", "", 1)
	after(errors.New("Fake is down."))
	after(errors.New("Fake is down."))
	expect("down twice", "Fake is down.", "", 2)
	after(TokenRefused{Title: "Fake"})
	expect("refused", refusal, problem, 3)
	after(errors.New("Fake is down."))
	expect("down once refused", "Fake is down.", problem, 4)
	after(nil)
	after(nil)
	expect("working", "", "", 5)
	after(TokenRefused{Title: "Fake"})
	connect()
	expect("token replaced", "", "", 7)
}

func TestAPollOutWhileItsTokenIsReplacedSaysNothingOfTheNewOne(t *testing.T) {
	fake := &fakeConnector{failure: TokenRefused{Title: "Fake"}, during: func() {
		if err := Disconnect("fake"); err != nil {
			t.Error(err)
		}
	}}
	Open(t.TempDir(), nil, fake)
	if _, err := Connect(t.Context(), "fake", "good-token"); err != nil {
		t.Fatal(err)
	}
	Poll(t.Context(), "fake", "valid", "1")
	if listed, _ := List(); listed[0].Problem != "" || Failure("fake", "valid") != "" {
		t.Errorf("listed %+v, failure %q", listed, Failure("fake", "valid"))
	}
}
