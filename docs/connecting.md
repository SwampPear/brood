# Connecting to brood

**Status: built (a1e539b).** One brood serves everyone who uses it. On its own machine you reach it on the local port. Anyone else reaches it over brood's own SSH server, with a key the host has linked to their name. The code is `brood/src/listeners/{port,ssh}.go`, `brood/src/lib/auth/{keys,host_key}.go`, `brood/src/lib/users/user.go` and `brood/src/app/users.go`.

## Principles

- **Who you are decides what you are, not how you connected.** Every request carries a user. Nobody is the owner because of the port they came in on.
- **A key is a person.** The users file links each public key to one name. The login name you type in `ssh alice@host` is ignored.
- **SSH reaches the api and nothing else.** brood forwards channels to its api and refuses a shell, a command and every other request. A user gets no account on the host.
- **One way to add a key.** The host pastes the public key the person sends. brood fetches keys from nowhere.

## On the machine brood runs on

Start brood:

```sh
brood serve
```

It listens on `http://127.0.0.1:4100`, and every request there is from the user logged in on the machine. Its status says who brood sees:

```sh
curl http://127.0.0.1:4100/api/status
```

```json
{"version":"0.3.3","user":"michaelvaden"}
```

Anyone with an account on the machine can reach the local port, and brood takes them for you. Run a shared brood on a machine that is yours alone.

## Letting others in

1. **Each person sends you their public key.** It is the one line in `~/.ssh/id_ed25519.pub`. It is public, so any channel will do. Without one, they make it with `ssh-keygen -t ed25519`.
2. **Link the key to their name.**

   ```sh
   curl http://127.0.0.1:4100/api/users -d '{"name": "alice", "key": "ssh-ed25519 AAAA… alice@laptop"}'
   ```

   brood must be running: start it as above. A person may have several keys, one for each machine: add each under the same name. A key belongs to one user, and adding it to a second is refused.
3. **Serve over SSH as well.**

   ```sh
   brood serve --ssh :2222
   ```

   The local port stays on for you. Open port 2222 to the people you added, and to nobody else if you can.

To take someone out, remove them. It takes effect at their next connection, with no restart:

```sh
curl -X DELETE http://127.0.0.1:4100/api/users -d '{"name": "alice"}'
```

Both are routes of the api, so anyone you let in can add and remove users too, until there are roles.

## Connecting from another machine

Forward a local port to brood and leave it running:

```sh
ssh -N -L 4100:brood:80 -p 2222 alice@host
```

brood's api is now at `http://127.0.0.1:4100` on your machine, and every request there is from you as the host named you. The `brood:80` part is not looked up anywhere: brood sends every forwarded channel to its api.

The first time, ssh asks you to trust brood's host key. Ask the host for its fingerprint and compare before you say yes:

```sh
ssh-keygen -lf "$HOME/Library/Application Support/brood/ssh_host_ed25519_key"
```

## Where brood keeps this

Both files are in brood's data folder. On macOS that is `~/Library/Application Support/brood/`, and on Linux `~/.config/brood/`. `--data <dir>` on `serve` puts them elsewhere.

- **`users`**, one line per key: `<name> <public key>`. brood reads it again on every connection.
- **`ssh_host_ed25519_key`**, the server's own key. brood makes it the first time it serves over SSH. Delete it and every user is asked to trust a new key.

## When it does not connect

- **`Permission denied (publickey)`.** The key ssh offered is not in the users file. Check `ssh -v` for the key it tried, and `-i ~/.ssh/<key>` to pick another.
- **`administratively prohibited: brood only forwards to its api`.** ssh asked for a shell or a command. Connect with `-N -L` as above.
- **`403 this page cannot reach brood`.** A page in a browser called brood from an origin brood was not given. Start brood with `--origins`, such as `brood serve --origins http://localhost:3000`. curl and agents send no origin and are always answered.
- **`403 brood answers only to localhost`.** The request named brood by another host. Reach it as `127.0.0.1` or `localhost`, on the host and through the `ssh -N -L` line alike.
- **`curl: (7) Failed to connect to 127.0.0.1 port 4100`.** Nothing answers on the local port: on the host, start `brood serve`; elsewhere, start the `ssh -N -L` line.

## Later

- **`brood connect <host>`**, one command for the `ssh -N -L` line, so the UI and CLI find brood the same way wherever it runs.
- **Roles.** Every user can do everything today. Owner comes back as something a user holds, not a port.
