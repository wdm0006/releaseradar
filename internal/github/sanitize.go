package github

import "strings"

// StripControl removes control characters other than newline and tab, so text
// from a repository cannot send escape sequences to the terminal.
func StripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return -1
		}
		return r
	}, s)
}

// Sanitized returns the release with control characters removed from its text.
func (r Release) Sanitized() Release {
	r.Name = StripControl(r.Name)
	r.TagName = StripControl(r.TagName)
	r.Body = StripControl(r.Body)
	r.Author.Login = StripControl(r.Author.Login)
	return r
}
