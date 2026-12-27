package core

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// GitAccess is a named way to reach the repositories of one Git server over HTTPS. Its token comes from a credential
// helper, which Git asks and qargus does not see, or from the vault.
type GitAccess struct {
	// ID is random and stays for good; a project refers to it.
	ID      string
	Name    string
	Comment string
	// Server is the host name as the addresses of the remotes have it, in lower case and without a port.
	Server string
	// Paths are the paths on the server the access is for, such as "acme" or "customer/shop"; none means all.
	Paths []string
	// Source is where the token comes from; empty means GitSourceHelper for a new access.
	Source GitSource
	// Helper is the value of credential.helper for Git, empty for GitSourceVault. Only a person may see it: a surface
	// does not give it to an agent, and no message of the core has it.
	Helper string
	// Address is https://host or https://host:port where that differs from Server; empty means https://Server.
	Address string
	// User is the user name the helper is asked for; empty leaves the choice to the helper. With a token in the vault it
	// is the user name for the server; empty means GitTokenUser.
	User string
	// Expires is the day the credentials expire, as YYYY-MM-DD, or empty.
	Expires   string
	CreatedAt time.Time
}

// The settings of a Git access as a SettingError names them.
const (
	GitAccessName    = "name"
	GitAccessComment = "comment"
	GitAccessServer  = "server"
	GitAccessPaths   = "paths"
	GitAccessSource  = "source"
	GitAccessHelper  = "helper"
	GitAccessAddress = "address"
	GitAccessUser    = "user"
	GitAccessExpires = "expires"
)

// gitAccessWarnDays is how many days before its end an access counts as expiring.
const gitAccessWarnDays = 14

const (
	maxAccessName    = 63
	maxAccessComment = 200
	maxAccessValue   = 1000
)

var (
	accessID   = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
	serverName = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9])?$`)
)

// normalize brings all values into their stored form or refuses one with a SettingError. No refusal repeats a
// value that may hold a password.
func (a *GitAccess) normalize() error {
	if a.Source == "" {
		a.Source = GitSourceHelper
	}
	if a.Source != GitSourceHelper && a.Source != GitSourceVault {
		return refuse(GitAccessSource, fmt.Errorf("%w: the token of a Git access comes from a helper or from the vault", ErrInvalid))
	}
	for _, set := range []struct {
		setting string
		value   *string
		check   func(string) (string, error)
	}{
		{GitAccessName, &a.Name, checkAccessName}, {GitAccessComment, &a.Comment, checkAccessComment},
		{GitAccessServer, &a.Server, checkServer}, {GitAccessHelper, &a.Helper, a.checkHelper},
		{GitAccessAddress, &a.Address, checkAddress}, {GitAccessUser, &a.User, checkUser},
		{GitAccessExpires, &a.Expires, checkExpires},
	} {
		value, err := set.check(strings.TrimSpace(*set.value))
		if err != nil {
			return refuse(set.setting, err)
		}
		*set.value = value
	}
	paths, err := checkPaths(a.Paths)
	a.Paths = paths
	return refuse(GitAccessPaths, err)
}

// plainText accepts one line of at most limit characters.
func plainText(text string, limit int) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit && strings.IndexFunc(text, unicode.IsControl) < 0
}

func checkAccessName(name string) (string, error) {
	if name == "" || !plainText(name, maxAccessName) || strings.HasPrefix(name, "-") || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("%w: %q is not a usable name for a Git access (up to %d characters, no slash, no - at the start)",
			ErrInvalid, name, maxAccessName)
	}
	if accessID.MatchString(name) {
		return "", fmt.Errorf("%w: a Git access cannot be named like an ID (32 hexadecimal characters)", ErrInvalid)
	}
	return name, nil
}

func checkAccessComment(text string) (string, error) {
	if !plainText(text, maxAccessComment) {
		return "", fmt.Errorf("%w: the comment must be one line of up to %d characters", ErrInvalid, maxAccessComment)
	}
	return text, nil
}

func usableServer(host string) bool {
	return len(host) <= 253 && serverName.MatchString(host) || net.ParseIP(host) != nil
}

func checkServer(host string) (string, error) {
	host = strings.ToLower(host)
	if !usableServer(host) {
		return "", fmt.Errorf("%w: the server is not a host name: give it as the address of the remote has it, "+
			"such as git.example.com, without protocol, user, port and path", ErrInvalid)
	}
	return host, nil
}

func (a *GitAccess) checkHelper(helper string) (string, error) {
	if a.Source == GitSourceVault {
		if helper != "" {
			return "", fmt.Errorf("%w: a Git access with its token in the vault has no credential helper", ErrInvalid)
		}
		return "", nil
	}
	if helper == "" || !plainText(helper, maxAccessValue) {
		return "", fmt.Errorf("%w: a Git access needs a credential helper on one line, as credential.helper of Git takes it", ErrInvalid)
	}
	return helper, nil
}

func checkAddress(address string) (string, error) {
	if address == "" {
		return "", nil
	}
	u, err := url.Parse(address)
	if err != nil || strings.ToLower(u.Scheme) != "https" || u.User != nil || u.Opaque != "" ||
		strings.Trim(u.Path, "/") != "" || strings.ContainsAny(address, "?#") || !usableServer(strings.ToLower(u.Hostname())) || !usablePort(u) {
		return "", fmt.Errorf("%w: the HTTPS address is not usable: give https://host or https://host:port, without user, password and path", ErrInvalid)
	}
	return "https://" + hostPort(strings.ToLower(u.Hostname()), httpsPort(u)), nil
}

func usablePort(u *url.URL) bool {
	if u.Port() == "" {
		return !strings.HasSuffix(u.Host, ":")
	}
	n, err := strconv.Atoi(u.Port())
	return err == nil && n >= 1 && n <= 65535 && u.Port() == strconv.Itoa(n)
}

// httpsPort is the port of the URL, empty for the usual one.
func httpsPort(u *url.URL) string {
	if u.Port() == "443" {
		return ""
	}
	return u.Port()
}

// hostPort joins them for a URL; the port may be empty.
func hostPort(host, port string) string {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == "" {
		return host
	}
	return host + ":" + port
}

func checkUser(user string) (string, error) {
	if !plainText(user, maxAccessValue) || strings.Contains(user, ":") {
		return "", fmt.Errorf("%w: the user name must be one line without a colon", ErrInvalid)
	}
	return user, nil
}

func checkExpires(day string) (string, error) {
	if day == "" {
		return "", nil
	}
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return "", fmt.Errorf("%w: %q is not a day: give it as YYYY-MM-DD", ErrInvalid, day)
	}
	return day, nil
}

func checkPaths(list []string) ([]string, error) {
	var out []string
	for _, entry := range list {
		clean, ok := repoPath(strings.TrimSpace(entry))
		if !ok || strings.ContainsAny(clean, `*?,:\`) || !plainText(clean, maxAccessValue) {
			return nil, fmt.Errorf("%w: %q is not a usable path on the server: give an owner or a repository, such as acme "+
				"or customer/shop, without wildcards", ErrInvalid, entry)
		}
		clean = strings.TrimSuffix(clean, ".git")
		known := false
		for _, o := range out {
			known = known || strings.EqualFold(o, clean)
		}
		if !known {
			out = append(out, clean)
		}
	}
	return out, nil
}

// Origin is the one server the access and its token are for, as https://host or https://host:port.
func (a GitAccess) Origin() string {
	if a.Address != "" {
		return a.Address
	}
	return "https://" + hostPort(a.Server, "")
}

// Label names the access in a message: name, ID and the start of the comment.
func (a GitAccess) Label() string {
	text := fmt.Sprintf("%q (%s", a.Name, a.ID)
	if a.Comment != "" {
		comment := []rune(a.Comment)
		if len(comment) > 60 {
			comment = append(comment[:60:60], '…')
		}
		text += ", " + string(comment)
	}
	return text + ")"
}

// DaysLeft is how many days the credentials still hold on the day of now: 0 on the last day, negative after it.
// ok is false without a date.
func (a GitAccess) DaysLeft(now time.Time) (days int, ok bool) {
	end, err := time.Parse(time.DateOnly, a.Expires)
	if err != nil {
		return 0, false
	}
	y, m, d := now.Date()
	return int(end.Sub(time.Date(y, m, d, 0, 0, 0, 0, time.UTC)).Hours() / 24), true
}

// Expiring reports whether the access needs a look: from 14 days before its last day on, and after it.
func (a GitAccess) Expiring(now time.Time) bool {
	days, ok := a.DaysLeft(now)
	return ok && days <= gitAccessWarnDays
}
