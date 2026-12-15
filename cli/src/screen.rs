//! What the brood command shows in the terminal.

const CLEAR: &str = "\x1b[H\x1b[2J";

pub fn starting() -> String {
    format!("{CLEAR}{}", draw(&["brood", "starting…"]))
}

pub fn ready(site: &str) -> String {
    format!("{CLEAR}{}", draw(&["brood", site]))
}

fn draw(lines: &[&str]) -> String {
    let width = lines
        .iter()
        .map(|line| line.chars().count())
        .max()
        .unwrap_or(0);
    let mut drawn = format!("\n  ╭{}╮\n", "─".repeat(width + 4));
    for line in lines {
        let pad = " ".repeat(width - line.chars().count());
        drawn.push_str(&format!("  │  {line}{pad}  │\n"));
    }
    drawn.push_str(&format!("  ╰{}╯\n\n", "─".repeat(width + 4)));
    drawn
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_ready_screen_is_brood_with_the_site_link_under_it() {
        let rows: Vec<String> = ready("http://127.0.0.1:5001")
            .lines()
            .filter(|line| line.starts_with("  │"))
            .map(|line| line.trim().trim_matches('│').trim().to_string())
            .collect();
        assert_eq!(rows, ["brood", "http://127.0.0.1:5001"]);
    }

    #[test]
    fn every_row_of_the_box_is_the_same_width() {
        let drawn = ready("http://127.0.0.1:5001");
        let widths: std::collections::HashSet<usize> = drawn
            .lines()
            .filter(|line| line.starts_with("  "))
            .map(|line| line.chars().count())
            .collect();
        assert_eq!(widths.len(), 1, "{drawn}");
    }
}
