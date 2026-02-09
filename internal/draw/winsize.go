package draw

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseWinsize parses a window size string. Formats:
//
//	"WxH" — width x height (min at 0,0)
//	"WxH@X,Y" — width x height at position X,Y
//	"X0 Y0 X1 Y1" or "X0,Y0,X1,Y1" — explicit rectangle
//
// Returns the rectangle, whether min was explicitly specified, and any error.
func ParseWinsize(s string) (r Rectangle, haveMin bool, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Rectangle{}, false, fmt.Errorf("bad syntax in window size ''")
	}

	// Try WxH format
	if idx := strings.Index(s, "x"); idx > 0 {
		w, e1 := strconv.Atoi(s[:idx])
		if e1 != nil {
			return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
		}
		rest := s[idx+1:]
		if at := strings.Index(rest, "@"); at >= 0 {
			h, e2 := strconv.Atoi(rest[:at])
			if e2 != nil {
				return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
			}
			pos := rest[at+1:]
			var sep byte
			if ci := strings.IndexByte(pos, ','); ci >= 0 {
				sep = ','
			} else if si := strings.IndexByte(pos, ' '); si >= 0 {
				sep = ' '
			} else {
				return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
			}
			parts := strings.SplitN(pos, string(sep), 2)
			if len(parts) != 2 {
				return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
			}
			x, e3 := strconv.Atoi(parts[0])
			y, e4 := strconv.Atoi(parts[1])
			if e3 != nil || e4 != nil {
				return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
			}
			return Rect(x, y, x+w, y+h), true, nil
		}
		h, e2 := strconv.Atoi(rest)
		if e2 != nil {
			return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
		}
		return Rect(0, 0, w, h), false, nil
	}

	// Try "X0 Y0 X1 Y1" or "X0,Y0,X1,Y1" format
	var sep byte
	if strings.ContainsRune(s, ',') {
		sep = ','
	} else if strings.ContainsRune(s, ' ') {
		sep = ' '
	} else {
		return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
	}
	parts := strings.Split(s, string(sep))
	if len(parts) != 4 {
		return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
	}
	vals := make([]int, 4)
	for i, p := range parts {
		v, e := strconv.Atoi(p)
		if e != nil {
			return Rectangle{}, false, fmt.Errorf("bad syntax in window size '%s'", s)
		}
		vals[i] = v
	}
	return Rect(vals[0], vals[1], vals[2], vals[3]), true, nil
}
