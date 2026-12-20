// Bakes in the checkout this binary was built from, so `brood` runs that checkout's daemon and site wherever it is typed.
fn main() {
    let manifest = std::env::var("CARGO_MANIFEST_DIR").expect("cargo sets CARGO_MANIFEST_DIR");
    let root = std::path::Path::new(&manifest)
        .parent()
        .expect("cli/ sits inside the repo");
    println!("cargo:rustc-env=BROOD_REPO_ROOT={}", root.display());
}
