package main

import (
	"fmt"
	"net"
	"net/url"
)

var pr = fmt.Println

func urlParsing() {
	s := "postgres://user:pass@host.com:5432/path?k=v#f"

	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}

	pr(u.Scheme)

	pr(u.User)
	pr(u.User.Username())
	p, _ := u.User.Password()
	pr(p)

	pr(u.Host)
	host, port, _ := net.SplitHostPort(u.Host)
	pr(host)
	pr(port)

	pr(u.Path)
	pr(u.Fragment)

	pr(u.RawQuery)
	m, _ := url.ParseQuery(u.RawQuery)
	pr(m)
	pr(m["k"][0])
}
