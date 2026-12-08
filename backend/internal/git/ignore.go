package git

import "strings"

// Ignored answers which of the paths, relative to the checkout, git ignores. A path a negated pattern matches is not ignored: git check-ignore lists it all the same, so the pattern is read.
func Ignored(checkout string, paths []string) (map[string]bool, error) {
	result, err := RunWithInput(checkout, strings.Join(paths, "\x00")+"\x00", "--no-optional-locks", "check-ignore", "--stdin", "--verbose", "--non-matching", "-z")
	// check-ignore exits 1 when no path matched any pattern, which is an answer.
	if err != nil && result.Code != 1 {
		return nil, err
	}
	ignored := map[string]bool{}
	fields := strings.Split(result.Stdout, "\x00")
	for index := 0; index+3 < len(fields); index += 4 {
		source, pattern, path := fields[index], fields[index+2], fields[index+3]
		ignored[path] = source != "" && !strings.HasPrefix(pattern, "!")
	}
	return ignored, nil
}
