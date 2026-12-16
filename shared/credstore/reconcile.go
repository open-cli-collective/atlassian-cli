package credstore

// SectionsEqual reports whether two Sections describe the same
// credentials. URLs are normalized to base form so
// "https://acme.atlassian.net/wiki" and "https://acme.atlassian.net"
// don't read as different. AuthMethod "" is canonicalized to "basic"
// before comparison since legacy configs commonly omit the field while
// migrated configs write it explicitly.
func SectionsEqual(a, b Section) bool {
	return NormalizeBaseURL(a.URL) == NormalizeBaseURL(b.URL) &&
		a.Email == b.Email &&
		a.APIToken == b.APIToken &&
		canonAuthMethod(a.AuthMethod) == canonAuthMethod(b.AuthMethod) &&
		a.CloudID == b.CloudID
}

func canonAuthMethod(m string) string {
	if m == "" {
		return "basic"
	}
	return m
}
