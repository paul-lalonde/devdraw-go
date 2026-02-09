package draw

// Latin1 compose table entry.
type cvlist struct {
	ld string // leader characters (1 or 2 bytes)
	si string // option characters for final input
	so []rune // corresponding output rune for each si entry
}

// latintab is the compose table. Entries with longer ld come later,
// so a prefix search works correctly.
// This is a subset; the full table is generated from mklatinkbd.
var latintab = []cvlist{
	{"*", "ABGDEZHIKLMNCOPRSTUFXYWabgdezhiklmncoprstufxyw",
		[]rune{'Α', 'Β', 'Γ', 'Δ', 'Ε', 'Ζ', 'Η', 'Ι', 'Κ', 'Λ', 'Μ', 'Ν', 'Ξ', 'Ο', 'Π', 'Ρ', 'Σ', 'Τ', 'Υ', 'Φ', 'Χ', 'Ψ', 'Ω',
			'α', 'β', 'γ', 'δ', 'ε', 'ζ', 'η', 'ι', 'κ', 'λ', 'μ', 'ν', 'ξ', 'ο', 'π', 'ρ', 'σ', 'τ', 'υ', 'φ', 'χ', 'ψ', 'ω'}},
	{"`", "aeiouAEIOU",
		[]rune{'à', 'è', 'ì', 'ò', 'ù', 'À', 'È', 'Ì', 'Ò', 'Ù'}},
	{"'", "aeiouyAEIOUY",
		[]rune{'á', 'é', 'í', 'ó', 'ú', 'ý', 'Á', 'É', 'Í', 'Ó', 'Ú', 'Ý'}},
	{"^", "aeiouAEIOU",
		[]rune{'â', 'ê', 'î', 'ô', 'û', 'Â', 'Ê', 'Î', 'Ô', 'Û'}},
	{"~", "anoANO",
		[]rune{'ã', 'ñ', 'õ', 'Ã', 'Ñ', 'Õ'}},
	{"\"", "aeiouAEIOU",
		[]rune{'ä', 'ë', 'ï', 'ö', 'ü', 'Ä', 'Ë', 'Ï', 'Ö', 'Ü'}},
	{",", "cC",
		[]rune{'ç', 'Ç'}},
	{"<", "<",
		[]rune{'«'}},
	{">", ">",
		[]rune{'»'}},
	{"ss", "s",
		[]rune{'ß'}},
	// TODO: Complete table from mklatinkbd-generated latin1.h
}

const runeMax = 0x10FFFF

// unicode interprets k[0..n) as hex digits and returns the rune value.
func unicode(k []rune, n int) rune {
	var c rune
	for i := 0; i < n; i++ {
		c <<= 4
		ch := k[i]
		switch {
		case '0' <= ch && ch <= '9':
			c += ch - '0'
		case 'a' <= ch && ch <= 'f':
			c += 10 + ch - 'a'
		case 'A' <= ch && ch <= 'F':
			c += 10 + ch - 'A'
		default:
			return -1
		}
		if c > runeMax {
			return -1
		}
	}
	return c
}

// Latin1 attempts to compose a rune from the key sequence k[0..n).
// Returns the composed rune on success, -1 if the sequence is invalid,
// or a value < -1 (specifically -requiredN) if more input is needed.
func Latin1(k []rune, n int) rune {
	if n == 0 {
		return -1
	}

	// X prefix: unicode input
	if k[0] == 'X' {
		if n < 2 {
			return -2
		}
		if k[1] == 'X' {
			if n < 3 {
				return -3
			}
			if k[2] == 'X' {
				// XXX + 6 hex digits
				if n < 9 {
					if unicode(k[3:], n-3) < 0 {
						return -1
					}
					return rune(-(n + 1))
				}
				return unicode(k[3:], 6)
			}
			// XX + 5 hex digits
			if n < 7 {
				if unicode(k[2:], n-2) < 0 {
					return -1
				}
				return rune(-(n + 1))
			}
			return unicode(k[2:], 5)
		}
		// X + 4 hex digits
		if n < 5 {
			if unicode(k[1:], n-1) < 0 {
				return -1
			}
			return rune(-(n + 1))
		}
		return unicode(k[1:], 4)
	}

	for _, l := range latintab {
		if rune(l.ld[0]) != k[0] {
			continue
		}
		if n == 1 {
			return -2
		}
		var c rune
		if len(l.ld) == 1 {
			c = k[1]
		} else if rune(l.ld[1]) != k[1] {
			continue
		} else if n == 2 {
			return -3
		} else {
			c = k[2]
		}
		for j := 0; j < len(l.si); j++ {
			if rune(l.si[j]) == c {
				return l.so[j]
			}
		}
		return -1
	}
	return -1
}
