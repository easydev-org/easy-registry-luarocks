// Package luarocks serves the luarocks plain-HTTP package tree through easy-registry.
//
// luarocks has no protocol of its own: a client fetches an index file and then the
// artefact it names. That is exactly the path-keyed pull-through cache the
// httpcache library implements, so this package is a thin pin: it registers
// the single tree "luarocks".
package luarocks

import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("luarocks") }
