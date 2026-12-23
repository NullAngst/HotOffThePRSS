package destinations

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// A client that follows a 301, 302 or 303 turns the post into a plain page
// visit. The page answers 200, so the post would count as sent when nothing
// arrived. The usual cause is an http:// address on a site that moved to
// https://.

const maxRedirects = 10

// sameAddressOverHTTPS is true when only the scheme (and port) changed.
func sameAddressOverHTTPS(from, to *url.URL) bool {
	return from.Scheme == "http" && to.Scheme == "https" && from.Hostname() == to.Hostname() && from.Path == to.Path
}

// checkRedirect stops at a redirect that would lose the post. 307 and 308
// keep it, so those are followed. So is a 302 or 303 to somewhere else:
// services such as Google Apps Script answer that way after accepting a
// post, and calling it a failure would post the article again every check.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("too many redirects")
	}
	last := via[len(via)-1]
	if req.Method != last.Method &&
		(req.Response.StatusCode == http.StatusMovedPermanently || sameAddressOverHTTPS(last.URL, req.URL)) {
		return http.ErrUseLastResponse
	}
	return nil
}

// redirected explains it. Only the host is named: the rest of a webhook
// address is a secret, and this text ends up in the log.
func redirected(resp *http.Response) Result {
	to := "another address"
	if u, err := resp.Location(); err == nil {
		to = u.Scheme + "://" + u.Host
	}
	return Result{Message: fmt.Sprintf("Redirected (%d) to %s, which loses the post; correct the destination's address",
		resp.StatusCode, to)}
}
