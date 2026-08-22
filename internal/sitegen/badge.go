package sitegen

import (
	"fmt"
)

type badgeInput struct {
	Label string
	Value string
	Color string
}

func badgeColor(status string) string {
	switch status {
	case StatusUp:
		return "#4c1"
	case StatusDown:
		return "#e05d44"
	default:
		return "#9f9f9f"
	}
}

func renderBadge(label, value, color string) string {
	label = escXML(label)
	value = escXML(value)
	width := len(label)*7 + 20 + len(value)*7 + 20
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">
<title>%s: %s</title>
<linearGradient id="s" x2="0" y2="100%%"><stop offset="0" stop-color="#bbb" stop-opacity=".1"/><stop offset="1" stop-opacity=".1"/></linearGradient>
<clipPath id="r"><rect width="%d" height="20" rx="3" fill="#fff"/></clipPath>
<g clip-path="url(#r)">
<rect width="%d" height="20" fill="#555"/>
<rect x="%d" width="%d" height="20" fill="%s"/>
<rect width="%d" height="20" fill="url(#s)"/>
</g>
<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="11">
<text x="%d" y="14">%s</text>
<text x="%d" y="14">%s</text>
</g>
</svg>`,
		width, label, value, label, value,
		width,
		len(label)*7+20,
		len(label)*7+20, len(value)*7+20, color,
		width,
		(len(label)*7+20)/2+2, label,
		len(label)*7+20+(len(value)*7+20)/2+2, value)
}

func escXML(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '&':
			out = append(out, []byte("&amp;")...)
		case '<':
			out = append(out, []byte("&lt;")...)
		case '>':
			out = append(out, []byte("&gt;")...)
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

func statusValue(sv ServiceView) string {
	switch sv.Status {
	case StatusUp:
		return fmt.Sprintf("up %.2f%%", sv.UptimePct)
	case StatusDown:
		return "down"
	default:
		return "no data"
	}
}
