package tests

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/SwampPear/brood/code/app"
	"golang.org/x/crypto/ssh"
)

// newKey returns a fresh SSH key and its public key as a line of ~/.ssh/id_ed25519.pub.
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

// serveOverSSH starts brood with SSH on, keeping its data in the folder, and returns the SSH address.
func serveOverSSH(t *testing.T, data string) string {
	t.Helper()
	address := "127.0.0.1:" + freePort(t)
	startBrood(t, func() bool {
		connection, err := net.Dial("tcp", address)
		if err == nil {
			_ = connection.Close()
		}
		return err == nil
	}, "serve", "--port", freePort(t), "--ssh", address, "--data", data)
	return address
}

// dialSSH connects to brood over SSH with the key.
func dialSSH(address string, key ssh.Signer) (*ssh.Client, error) {
	return ssh.Dial("tcp", address, &ssh.ClientConfig{
		User:            "anyone",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(key)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
}

// statusOverSSH asks brood for its status through a channel forwarded over the SSH connection.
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

// TestAUserReachesBroodOverSSHWithTheirKey checks a request forwarded over SSH is from the user the key is linked to.
func TestAUserReachesBroodOverSSHWithTheirKey(t *testing.T) {
	data := t.TempDir()
	key, publicKey := newKey(t)
	if added := brood(t, "", "user", "add", "alice", "--key", publicKey, "--data", data); !added.succeeded {
		t.Fatalf("user add failed: %s", added.stderr)
	}
	client, err := dialSSH(serveOverSSH(t, data), key)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if name := statusOverSSH(t, client).User; name != "alice" {
		t.Fatalf("user is %q, want alice", name)
	}
}

// TestBroodRefusesAKeyNoUserHas checks an SSH connection with an unknown key is refused.
func TestBroodRefusesAKeyNoUserHas(t *testing.T) {
	key, _ := newKey(t)
	if client, err := dialSSH(serveOverSSH(t, t.TempDir()), key); err == nil {
		client.Close()
		t.Fatal("brood let in a key no user has")
	}
}

// TestARemovedUserIsRefused checks removing a user stops their key at the next connection, without restarting brood.
func TestARemovedUserIsRefused(t *testing.T) {
	data := t.TempDir()
	key, publicKey := newKey(t)
	brood(t, "", "user", "add", "alice", "--key", publicKey, "--data", data)
	address := serveOverSSH(t, data)
	if removed := brood(t, "", "user", "remove", "alice", "--data", data); !removed.succeeded {
		t.Fatalf("user remove failed: %s", removed.stderr)
	}
	if client, err := dialSSH(address, key); err == nil {
		client.Close()
		t.Fatal("brood let in a removed user")
	}
}

// TestSSHGivesNoShell checks brood refuses a session, so a user can only reach the api.
func TestSSHGivesNoShell(t *testing.T) {
	data := t.TempDir()
	key, publicKey := newKey(t)
	brood(t, "", "user", "add", "alice", "--key", publicKey, "--data", data)
	client, err := dialSSH(serveOverSSH(t, data), key)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if session, err := client.NewSession(); err == nil {
		session.Close()
		t.Fatal("brood opened a session")
	}
}

// TestUserAddRefusesABadOrRepeatedKey checks user add takes only one valid key, once.
func TestUserAddRefusesABadOrRepeatedKey(t *testing.T) {
	data := t.TempDir()
	_, publicKey := newKey(t)
	if bad := brood(t, "", "user", "add", "alice", "--key", "ssh-ed25519 nonsense", "--data", data); bad.succeeded || !strings.Contains(bad.stderr, "is not one public SSH key") {
		t.Fatalf("user add of a bad key printed %q", bad.stderr)
	}
	brood(t, "", "user", "add", "alice", "--key", publicKey, "--data", data)
	if again := brood(t, "", "user", "add", "bob", "--key", publicKey, "--data", data); again.succeeded || !strings.Contains(again.stderr, "already linked to alice") {
		t.Fatalf("user add of a linked key printed %q", again.stderr)
	}
}
