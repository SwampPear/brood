// Tests of reaching brood over SSH: linked, unknown and removed keys, the refusal of a shell, and the keys adding a user rejects.

package tests

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/app"
	"golang.org/x/crypto/ssh"
)

// Returns a fresh SSH key and its public key as a line of ~/.ssh/id_ed25519.pub.
func newKey(t *testing.T) (ssh.Signer, string) {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return signer, strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
}

// Starts brood with SSH on, and returns its SSH address and the address of its api on the local port.
func serveOverSSH(t *testing.T) (string, string) {
	t.Helper()
	address := "127.0.0.1:" + freePort(t)
	port := freePort(t)
	startBrood(t, func() bool {
		connection, err := net.Dial("tcp", address)
		if err == nil {
			_ = connection.Close()
		}
		return err == nil
	}, "serve", "--port", port, "--ssh", address, "--data", t.TempDir())
	return address, "http://127.0.0.1:" + port
}

// Sends the users route the JSON body, and returns the status code and what brood answered.
func changeUsers(t *testing.T, method, api, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequest(method, api+"/api/users", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(answer)
}

// Links the public key to the user through the api.
func addUser(t *testing.T, api, name, publicKey string) (int, string) {
	t.Helper()
	body, err := json.Marshal(app.UserToAdd{Name: name, Key: publicKey})
	if err != nil {
		t.Fatal(err)
	}
	return changeUsers(t, http.MethodPost, api, string(body))
}

// Connects to brood over SSH with the key.
func dialSSH(address string, key ssh.Signer) (*ssh.Client, error) {
	return ssh.Dial("tcp", address, &ssh.ClientConfig{
		User:            "anyone",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(key)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
}

// Asks brood for its status through a channel forwarded over the SSH connection.
func statusOverSSH(t *testing.T, client *ssh.Client) app.Status {
	t.Helper()
	httpClient := http.Client{Transport: &http.Transport{
		DialContext: func(context.Context, string, string) (net.Conn, error) { return client.Dial("tcp", "brood:80") },
	}}
	response, err := httpClient.Get("http://brood/api/status")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var status app.Status
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// Checks a request forwarded over SSH is from the user the key is linked to.
func TestAUserReachesBroodOverSSHWithTheirKey(t *testing.T) {
	address, api := serveOverSSH(t)
	key, publicKey := newKey(t)
	if code, answer := addUser(t, api, "alice", publicKey); code != http.StatusNoContent {
		t.Fatalf("adding a user answered %d %s", code, answer)
	}
	client, err := dialSSH(address, key)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if name := statusOverSSH(t, client).User; name != "alice" {
		t.Fatalf("user is %q, want alice", name)
	}
}

// Checks an SSH connection with an unknown key is refused.
func TestBroodRefusesAKeyNoUserHas(t *testing.T) {
	address, _ := serveOverSSH(t)
	key, _ := newKey(t)
	if client, err := dialSSH(address, key); err == nil {
		client.Close()
		t.Fatal("brood let in a key no user has")
	}
}

// Checks removing a user stops their key at the next connection, without restarting brood.
func TestARemovedUserIsRefused(t *testing.T) {
	address, api := serveOverSSH(t)
	key, publicKey := newKey(t)
	addUser(t, api, "alice", publicKey)
	if code, answer := changeUsers(t, http.MethodDelete, api, `{"name": "alice"}`); code != http.StatusNoContent {
		t.Fatalf("removing a user answered %d %s", code, answer)
	}
	if client, err := dialSSH(address, key); err == nil {
		client.Close()
		t.Fatal("brood let in a removed user")
	}
}

// Checks brood refuses a session, so a user can only reach the api.
func TestSSHGivesNoShell(t *testing.T) {
	address, api := serveOverSSH(t)
	key, publicKey := newKey(t)
	addUser(t, api, "alice", publicKey)
	client, err := dialSSH(address, key)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if session, err := client.NewSession(); err == nil {
		session.Close()
		t.Fatal("brood opened a session")
	}
}

// Checks adding a user takes only one valid key, once.
func TestAddingAUserRefusesABadOrRepeatedKey(t *testing.T) {
	_, api := serveOverSSH(t)
	_, publicKey := newKey(t)
	if code, answer := addUser(t, api, "alice", "ssh-ed25519 nonsense"); code != http.StatusBadRequest || !strings.Contains(answer, "is not one public SSH key") {
		t.Fatalf("adding a bad key answered %d %s", code, answer)
	}
	addUser(t, api, "alice", publicKey)
	if code, answer := addUser(t, api, "bob", publicKey); code != http.StatusBadRequest || !strings.Contains(answer, "already linked to alice") {
		t.Fatalf("adding a linked key answered %d %s", code, answer)
	}
}
