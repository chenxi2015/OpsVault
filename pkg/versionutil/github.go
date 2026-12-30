package versionutil

import "slices"

// DefaultGitHubProxies mirrors system.github_proxies in the embedded config.
var DefaultGitHubProxies = []string{
	"https://gh-proxy.com/",
	"https://gh-proxy.org/",
	"https://ghproxy.com/",
}

// GitHubProxies upgrades only the unmodified legacy defaults. Reconfig preserves
// existing lists, so older installations would otherwise keep probing retired hosts.
func GitHubProxies(configured []string) []string {
	if len(configured) == 0 || slices.Equal(configured, []string{
		"https://ghfast.top/",
		"https://mirror.ghproxy.com/",
		"https://ghproxy.net/",
		"https://hub.gitmirror.com/",
	}) {
		return DefaultGitHubProxies
	}
	return configured
}
