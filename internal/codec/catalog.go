package codec

import "net/url"

func catalogUse() { _ = ParseQuery(url.Values{}); _ = Page[int] }
