package common

import (
  "net/url"
)

func StripQuery(in string) string {
  u, _ := url.Parse(in)
  u.RawQuery = ""
  u.Fragment = ""
  return u.String()
}
