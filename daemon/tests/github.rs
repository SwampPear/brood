use brood_daemon::github::{GitHub, News, Opened};
use serde_json::{json, Value};
use std::os::unix::fs::PermissionsExt;

/// Stands in for gh: answers each page from a file beside it, or fails as `refusal` says.
const FAKE_GH: &str = r#"#!/bin/sh
here=$(dirname "$0")
echo "$*" >> "$here/asked"
if [ -f "$here/refusal" ]; then . "$here/refusal"; fi
for path; do :; done
list=${path%%\?*}
page="$here/${list##*/}-${path##*page=}.json"
if [ -f "$page" ]; then cat "$page"; else echo '[]'; fi
"#;

const WRITTEN_BY_GITHUB: &str = "words GitHub wrote";

struct Repo {
    dir: tempfile::TempDir,
    pulls: Vec<Value>, // Newest first, as are the issues.
    issues: Vec<Value>,
}

impl Repo {
    fn new() -> Repo {
        let dir = tempfile::tempdir().unwrap();
        let program = dir.path().join("gh");
        std::fs::write(&program, FAKE_GH).unwrap();
        std::fs::set_permissions(&program, std::fs::Permissions::from_mode(0o755)).unwrap();
        Repo {
            dir,
            pulls: vec![],
            issues: vec![],
        }
    }

    fn save(&self) {
        for (name, list) in [("pulls", &self.pulls), ("issues", &self.issues)] {
            for (index, page) in list.chunks(100).enumerate() {
                let file = self.dir.path().join(format!("{name}-{}.json", index + 1));
                std::fs::write(file, serde_json::to_vec(page).unwrap()).unwrap();
            }
        }
    }

    fn open_pull_request(&mut self, number: u64, author: &str) {
        let mut one = json!({ "number": number, "title": "a title", "author_association": author });
        self.pulls.insert(0, one.clone());
        one["pull_request"] = json!({ "url": "a url" });
        self.issues.insert(0, one);
        self.save();
    }

    fn open_issue(&mut self, number: u64) {
        let one = json!({ "number": number, "title": "a title", "author_association": "OWNER" });
        self.issues.insert(0, one);
        self.save();
    }

    fn refuse(&self, script: &str) {
        std::fs::write(self.dir.path().join("refusal"), script).unwrap();
    }

    fn asked(&self) -> Vec<String> {
        let asked = std::fs::read_to_string(self.dir.path().join("asked")).unwrap();
        asked.lines().map(str::to_owned).collect()
    }

    async fn poll(&self, opened: Opened, highest: Option<u64>) -> News {
        GitHub::new(self.dir.path().join("gh"))
            .opened_since("o/r", opened, highest)
            .await
            .unwrap()
    }

    async fn refusal(&self) -> String {
        GitHub::new(self.dir.path().join("gh"))
            .opened_since("o/r", Opened::PullRequest, Some(1))
            .await
            .unwrap_err()
            .to_string()
    }
}

fn news(numbers: &[u64], highest: u64) -> News {
    News {
        numbers: numbers.to_vec(),
        highest,
    }
}

#[tokio::test]
async fn each_thing_opened_since_the_last_poll_is_answered_once_oldest_first() {
    let mut repo = Repo::new();
    repo.open_pull_request(1, "OWNER");
    assert_eq!(repo.poll(Opened::PullRequest, None).await, news(&[], 1));
    repo.open_pull_request(3, "MEMBER");
    repo.open_pull_request(4, "COLLABORATOR");
    assert_eq!(
        repo.poll(Opened::PullRequest, Some(1)).await,
        news(&[3, 4], 4)
    );
    assert_eq!(repo.poll(Opened::PullRequest, Some(4)).await, news(&[], 4));
    assert_eq!(
        repo.asked()[0],
        "api --hostname github.com repos/o/r/pulls?state=all&sort=created&direction=desc&per_page=100&page=1"
    );
}

#[tokio::test]
async fn the_first_thing_opened_in_an_empty_repo_is_answered() {
    let mut repo = Repo::new();
    let marked = repo.poll(Opened::PullRequest, None).await;
    assert_eq!(marked, news(&[], 0));
    repo.open_pull_request(1, "OWNER");
    assert_eq!(
        repo.poll(Opened::PullRequest, Some(marked.highest)).await,
        news(&[1], 1)
    );
}

#[tokio::test]
async fn pages_are_read_back_to_the_last_seen_and_a_first_poll_reads_one() {
    let mut repo = Repo::new();
    for number in 1..=250 {
        repo.open_pull_request(number, "OWNER");
    }
    assert_eq!(repo.poll(Opened::PullRequest, None).await, news(&[], 250));
    assert_eq!(repo.asked().len(), 1);
    let since: Vec<u64> = (121..=250).collect();
    assert_eq!(
        repo.poll(Opened::PullRequest, Some(120)).await,
        news(&since, 250)
    );
    assert_eq!(repo.asked().len(), 3);
}

#[tokio::test]
async fn one_listed_on_two_pages_is_answered_once() {
    let mut repo = Repo::new();
    for number in 1..=150 {
        repo.open_pull_request(number, "OWNER");
    }
    let again = repo.pulls[99].clone();
    repo.pulls.insert(100, again);
    repo.save();
    let since: Vec<u64> = (11..=150).collect();
    assert_eq!(
        repo.poll(Opened::PullRequest, Some(10)).await,
        news(&since, 150)
    );
}

#[tokio::test]
async fn pull_requests_listed_among_the_issues_are_passed_over() {
    let mut repo = Repo::new();
    repo.open_issue(1);
    repo.open_issue(2);
    repo.open_pull_request(3, "OWNER");
    assert_eq!(repo.poll(Opened::Issue, Some(1)).await, news(&[2], 3));
}

#[tokio::test]
async fn an_outsiders_is_passed_over_and_still_moves_the_highest_on() {
    let mut repo = Repo::new();
    repo.open_pull_request(1, "OWNER");
    repo.open_pull_request(2, "OWNER");
    repo.open_pull_request(3, "CONTRIBUTOR");
    repo.open_pull_request(4, "NONE");
    assert_eq!(repo.poll(Opened::PullRequest, Some(1)).await, news(&[2], 4));
}

#[tokio::test]
async fn each_failure_has_its_own_words_and_none_of_githubs() {
    let repo = Repo::new();
    let said = format!("echo '{WRITTEN_BY_GITHUB}'; echo 'gh: {WRITTEN_BY_GITHUB}");
    for (script, words) in [
        (
            format!("{said}' >&2; exit 4"),
            "Nobody is signed in to GitHub: run gh auth login in a terminal.",
        ),
        (
            format!("{said} (HTTP 401)' >&2; exit 1"),
            "GitHub no longer takes this login: run gh auth login in a terminal.",
        ),
        (
            format!("{said} (HTTP 404)' >&2; exit 1"),
            "GitHub has no such repo that this login can read.",
        ),
        (
            format!("{said} (HTTP 503)' >&2; exit 1"),
            "GitHub answered with an error, 503.",
        ),
        (
            format!("{said}' >&2; exit 1"),
            "GitHub could not be reached.",
        ),
        (
            format!("{said}' >&2; exit 0"),
            "GitHub's answer could not be read.",
        ),
    ] {
        repo.refuse(&script);
        assert_eq!(repo.refusal().await, words);
    }
}

#[tokio::test]
async fn a_machine_without_gh_says_so() {
    let repo = Repo::new();
    std::fs::remove_file(repo.dir.path().join("gh")).unwrap();
    assert_eq!(
        repo.refusal().await,
        "Reaching GitHub needs its gh command, which is not installed."
    );
}
