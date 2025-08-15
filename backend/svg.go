package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

// this would have been really tedious to do by hand,
// so this one remote part of the project is AI generated & hand tweaked where necessary

// CubicBezier represents a cubic Bézier curve with four control points.
// P0: Start point
// P1: First control point
// P2: Second control point
// P3: End point
type CubicBezier struct {
	P0, P1, P2, P3 complex128
}

func (cb CubicBezier) String() string {
	return fmt.Sprintf("CubicBezier(P0:%.2f, P1:%.2f, P2:%.2f, P3:%.2f)", cb.P0, cb.P1, cb.P2, cb.P3)
}

// PointAt calculates the point on the cubic Bézier curve for parameter t.
// t is typically in the range [0, 1], where t=0 is the start point (P0)
// and t=1 is the end point (P3).
func (cb *CubicBezier) PointAt(t float64) complex128 {
	if t < 0 {
		t = 0
	} // Optional: clamp t to [0, 1]
	if t > 1 {
		t = 1
	} // Optional: clamp t to [0, 1]

	oneMinusT := 1.0 - t

	// Bernstein basis polynomials for a cubic Bézier curve:
	// B0(t) = (1-t)^3
	// B1(t) = 3 * t * (1-t)^2
	// B2(t) = 3 * t^2 * (1-t)
	// B3(t) = t^3

	// It's often more efficient to calculate powers directly
	oneMinusTSquared := oneMinusT * oneMinusT
	oneMinusTCubed := oneMinusTSquared * oneMinusT

	tSquared := t * t
	tCubed := tSquared * t

	// P(t) = P0*(1-t)^3 + P1*3*t*(1-t)^2 + P2*3*t^2*(1-t) + P3*t^3
	term0 := cb.P0 * complex(oneMinusTCubed, 0)
	term1 := cb.P1 * complex(3.0*t*oneMinusTSquared, 0)
	term2 := cb.P2 * complex(3.0*tSquared*oneMinusT, 0)
	term3 := cb.P3 * complex(tCubed, 0)

	return term0 + term1 + term2 + term3
}

type pathParser struct {
	data            string
	cursor          int
	beziers         []CubicBezier
	currentPoint    complex128
	startOfSubpath  complex128
	lastCmd         rune
	lastCtrlPtCubic complex128 // For 'S' command (second control point of previous C/S)
	lastCtrlPtQuad  complex128 // For 'T' command (control point of previous Q/T)
}

func newPathParser(pathData string) *pathParser {
	return &pathParser{
		data: pathData,
	}
}

// skipWhitespaceAndCommas skips any leading whitespace or commas.
func (p *pathParser) skipWhitespaceAndCommas() {
	for p.cursor < len(p.data) {
		r := rune(p.data[p.cursor])
		if unicode.IsSpace(r) || r == ',' {
			p.cursor++
		} else {
			break
		}
	}
}

// parseNumber parses a floating-point number from the current cursor position.
// It correctly handles integers, decimals, and scientific 'e'/'E' notation.
// The core conversion from the identified number string to a float64 is done
// using the standard library's strconv.ParseFloat.
func (p *pathParser) parseNumber() (float64, error) {
	p.skipWhitespaceAndCommas()
	start := p.cursor
	if start >= len(p.data) {
		return 0, fmt.Errorf("expected number, got EOF")
	}

	hasSign := false
	// Handle sign
	if p.data[p.cursor] == '-' || p.data[p.cursor] == '+' {
		p.cursor++
		hasSign = true
	}
	cursorAfterSign := p.cursor // Position after any sign, where digits/decimal should start

	// Handle integer part
	for p.cursor < len(p.data) && unicode.IsDigit(rune(p.data[p.cursor])) {
		p.cursor++
	}

	// Handle decimal part
	if p.cursor < len(p.data) && p.data[p.cursor] == '.' {
		p.cursor++ // consume '.'
		// Continue consuming digits after the decimal point
		for p.cursor < len(p.data) && unicode.IsDigit(rune(p.data[p.cursor])) {
			p.cursor++
		}
	}

	// Handle exponent part (e.g., e-5, E+10, e12)
	// An exponent is only valid if some numeric part (digits or a decimal point) has been parsed.
	// The check `p.cursor > cursorAfterSign` ensures this (i.e., we've consumed more than just a potential sign).
	if p.cursor > cursorAfterSign && p.cursor < len(p.data) && (p.data[p.cursor] == 'e' || p.data[p.cursor] == 'E') {
		cursorBeforeExponent := p.cursor // Store cursor position before 'e'/'E' for potential backtracking
		p.cursor++                       // consume 'e' or 'E'

		// Optional sign for exponent
		if p.cursor < len(p.data) && (p.data[p.cursor] == '+' || p.data[p.cursor] == '-') {
			p.cursor++
		}

		// Exponent digits (at least one digit is required for a valid exponent by strconv.ParseFloat)
		exponentDigitsStart := p.cursor
		for p.cursor < len(p.data) && unicode.IsDigit(rune(p.data[p.cursor])) {
			p.cursor++
		}

		if p.cursor == exponentDigitsStart { // No digits found after 'e' or 'e[+-]'
			// This means the 'e' and its optional sign were not part of a valid exponent for *this* number token.
			// Example: "10eL" should parse "10", leaving "eL" for later.
			// Backtrack cursor to before the 'e'/'E' so it's not included in numStr.
			p.cursor = cursorBeforeExponent
		}
	}

	// Check if any numeric content was actually parsed (not just a sign, or nothing at all).
	// If p.cursor is still at cursorAfterSign, it means no digits, decimal, or valid exponent part was consumed.
	if p.cursor == cursorAfterSign {
		// If hasSign is true, we only saw a sign (e.g., "M - L").
		// If hasSign is false, p.cursor == start, so nothing was consumed (e.g., current char is 'L').
		p.cursor = start // Backtrack fully if it wasn't a number.
		// The error message can be more specific depending on whether a sign was seen or not.
		if hasSign {
			return 0, fmt.Errorf("isolated sign found at position %d, not a complete number", start)
		}
		return 0, fmt.Errorf("expected number at position %d but found '%c'", start, p.data[start])
	}

	// Extract the identified number string
	numStr := p.data[start:p.cursor]

	// Use the standard library's strconv.ParseFloat for the actual conversion
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		// This error means that the string numStr, despite our tokenization efforts,
		// is still not a valid float representation according to Go's standard parser.
		// This could indicate a very unusual number format in the SVG or a bug in our tokenization.
		return 0, fmt.Errorf("error parsing extracted string '%s' as float: %w", numStr, err)
	}

	return val, nil
}

func (p *pathParser) parseNumbers(count int) ([]float64, error) {
	nums := make([]float64, count)
	for i := 0; i < count; i++ {
		num, err := p.parseNumber()
		if err != nil {
			return nil, fmt.Errorf("error parsing number %d of %d: %w", i+1, count, err)
		}
		nums[i] = num
	}
	return nums, nil
}

// lineToCubic converts a line segment to a degenerate cubic Bézier.
func lineToCubic(p0, p3 complex128) CubicBezier {
	// Control points can be placed along the line segment.
	// A common way is P1 = P0 + (P3-P0)/3 and P2 = P3 - (P3-P0)/3
	// which simplifies to P1 = (2*P0 + P3)/3 and P2 = (P0 + 2*P3)/3
	p1 := (2*p0 + p3) / 3.0
	p2 := (p0 + 2*p3) / 3.0
	return CubicBezier{P0: p0, P1: p1, P2: p2, P3: p3}
}

// quadraticToCubic converts a quadratic Bézier to a cubic Bézier.
// Quadratic: Q0, Q1, Q2
// Cubic: P0, P1, P2, P3
func quadraticToCubic(q0, q1, q2 complex128) CubicBezier {
	p0 := q0
	p1 := q0 + (2.0/3.0)*(q1-q0)
	p2 := q2 + (2.0/3.0)*(q1-q2)
	p3 := q2
	return CubicBezier{P0: p0, P1: p1, P2: p2, P3: p3}
}

func (p *pathParser) addBezier(b CubicBezier) {
	p.beziers = append(p.beziers, b)
}

func (p *pathParser) Parse() ([]CubicBezier, error) {
	var cmd rune
	var implicitCmd rune // For commands like M 10 10 20 20 (implicit L)

	for p.cursor < len(p.data) {
		p.skipWhitespaceAndCommas()
		if p.cursor >= len(p.data) {
			break
		}

		peekChar := rune(p.data[p.cursor])
		isCmdChar := unicode.IsLetter(peekChar)

		if isCmdChar {
			cmd = peekChar
			p.cursor++
			// For M/m, subsequent coordinate pairs are implicit L/l
			if cmd == 'M' || cmd == 'm' {
				implicitCmd = rune(strings.ToLower(string(cmd))[0] - ('m' - 'l')) // 'm' -> 'l', 'M' -> 'L'
			} else {
				implicitCmd = cmd // Other commands repeat themselves
			}
		} else if implicitCmd != 0 {
			// No new command letter, so use the implicit command
			cmd = implicitCmd
		} else {
			return nil, fmt.Errorf("expected command letter at position %d", p.cursor)
		}

		isRelative := unicode.IsLower(cmd)
		cmdUpper := unicode.ToUpper(cmd)

		var nums []float64
		var err error

		switch cmdUpper {
		case 'M': // MoveTo: x y
			nums, err = p.parseNumbers(2)
			if err != nil {
				return nil, fmt.Errorf("M/m: %w", err)
			}
			pt := complex(nums[0], nums[1])
			if isRelative && len(p.beziers) > 0 { // Relative M is relative to currentPoint only if path has started
				p.currentPoint += pt
			} else {
				p.currentPoint = pt // Absolute M, or first M/m
			}
			p.startOfSubpath = p.currentPoint
			p.lastCmd = cmd // Store the original M/m
			// Next implicit command is L/l
			if isRelative {
				implicitCmd = 'l'
			} else {
				implicitCmd = 'L'
			}

		case 'L': // LineTo: x y
			nums, err = p.parseNumbers(2)
			if err != nil {
				return nil, fmt.Errorf("L/l: %w", err)
			}
			target := complex(nums[0], nums[1])
			if isRelative {
				target += p.currentPoint
			}
			p.addBezier(lineToCubic(p.currentPoint, target))
			p.currentPoint = target
			p.lastCmd = cmd

		case 'H': // Horizontal LineTo: x
			nums, err = p.parseNumbers(1)
			if err != nil {
				return nil, fmt.Errorf("H/h: %w", err)
			}
			x := nums[0]
			targetX := x
			if isRelative {
				targetX += real(p.currentPoint)
			}
			target := complex(targetX, imag(p.currentPoint))
			p.addBezier(lineToCubic(p.currentPoint, target))
			p.currentPoint = target
			p.lastCmd = cmd

		case 'V': // Vertical LineTo: y
			nums, err = p.parseNumbers(1)
			if err != nil {
				return nil, fmt.Errorf("V/v: %w", err)
			}
			y := nums[0]
			targetY := y
			if isRelative {
				targetY += imag(p.currentPoint)
			}
			target := complex(real(p.currentPoint), targetY)
			p.addBezier(lineToCubic(p.currentPoint, target))
			p.currentPoint = target
			p.lastCmd = cmd

		case 'C': // Cubic Bézier: x1 y1, x2 y2, x y
			nums, err = p.parseNumbers(6)
			if err != nil {
				return nil, fmt.Errorf("C/c: %w", err)
			}
			c1 := complex(nums[0], nums[1])
			c2 := complex(nums[2], nums[3])
			end := complex(nums[4], nums[5])

			if isRelative {
				c1 += p.currentPoint
				c2 += p.currentPoint
				end += p.currentPoint
			}
			p.addBezier(CubicBezier{P0: p.currentPoint, P1: c1, P2: c2, P3: end})
			p.currentPoint = end
			p.lastCtrlPtCubic = c2
			p.lastCmd = cmd

		case 'S': // Smooth Cubic Bézier: x2 y2, x y
			nums, err = p.parseNumbers(4)
			if err != nil {
				return nil, fmt.Errorf("S/s: %w", err)
			}
			c2 := complex(nums[0], nums[1])
			end := complex(nums[2], nums[3])

			var c1 complex128
			prevCmdUpper := unicode.ToUpper(p.lastCmd)
			if prevCmdUpper == 'C' || prevCmdUpper == 'S' {
				c1 = p.currentPoint + (p.currentPoint - p.lastCtrlPtCubic) // Reflect previous control point
			} else {
				c1 = p.currentPoint // If not preceded by C or S, first control point is current point
			}

			if isRelative {
				c2 += p.currentPoint
				end += p.currentPoint
			}
			p.addBezier(CubicBezier{P0: p.currentPoint, P1: c1, P2: c2, P3: end})
			p.currentPoint = end
			p.lastCtrlPtCubic = c2
			p.lastCmd = cmd

		case 'Q': // Quadratic Bézier: x1 y1, x y
			nums, err = p.parseNumbers(4)
			if err != nil {
				return nil, fmt.Errorf("Q/q: %w", err)
			}
			c1Quad := complex(nums[0], nums[1])
			endQuad := complex(nums[2], nums[3])

			if isRelative {
				c1Quad += p.currentPoint
				endQuad += p.currentPoint
			}
			p.addBezier(quadraticToCubic(p.currentPoint, c1Quad, endQuad))
			p.currentPoint = endQuad
			p.lastCtrlPtQuad = c1Quad
			p.lastCmd = cmd

		case 'T': // Smooth Quadratic Bézier: x y
			nums, err = p.parseNumbers(2)
			if err != nil {
				return nil, fmt.Errorf("T/t: %w", err)
			}
			endQuad := complex(nums[0], nums[1])

			var c1Quad complex128
			prevCmdUpper := unicode.ToUpper(p.lastCmd)
			if prevCmdUpper == 'Q' || prevCmdUpper == 'T' {
				c1Quad = p.currentPoint + (p.currentPoint - p.lastCtrlPtQuad) // Reflect previous control point
			} else {
				c1Quad = p.currentPoint // If not preceded by Q or T, control point is current point
			}

			if isRelative {
				endQuad += p.currentPoint
			}
			p.addBezier(quadraticToCubic(p.currentPoint, c1Quad, endQuad))
			p.currentPoint = endQuad
			p.lastCtrlPtQuad = c1Quad // Store the calculated (not parsed) control point
			p.lastCmd = cmd

		case 'Z': // ClosePath
			if p.currentPoint != p.startOfSubpath {
				p.addBezier(lineToCubic(p.currentPoint, p.startOfSubpath))
			}
			p.currentPoint = p.startOfSubpath
			p.lastCmd = cmd
			// According to spec, after Z, a new path starts, effectively with an M.
			// So, we clear implicitCmd, requiring a new M/m.
			implicitCmd = 0

		case 'A': // Arc - Not supported
			return nil, fmt.Errorf("arc command 'A'/'a' is not supported")

		default:
			return nil, fmt.Errorf("unknown command: %c", cmd)
		}
	}

	return p.beziers, nil
}

// ParseSVGPath is the main entry point to parse an SVG path string.
func ParseSVGPath(pathData string) ([]CubicBezier, error) {
	if strings.TrimSpace(pathData) == "" {
		return []CubicBezier{}, nil // Empty path is valid, no beziers
	}
	parser := newPathParser(pathData)
	return parser.Parse()
}

func ParseSVGAndCombinePaths(svgContent string) ([]CubicBezier, error) {
	var allBeziers []CubicBezier

	decoder := xml.NewDecoder(strings.NewReader(svgContent))

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break // End of SVG document
		}
		if err != nil {
			return nil, fmt.Errorf("error decoding SVG XML token: %w", err)
		}

		switch se := token.(type) {
		case xml.StartElement:
			// We are only interested in <path> elements.
			// SVG element names are typically lowercase.
			if strings.ToLower(se.Name.Local) == "path" {
				var dAttributeValue string
				foundD := false
				for _, attr := range se.Attr {
					// Attribute names can also be case-sensitive, 'd' is standard.
					if strings.ToLower(attr.Name.Local) == "d" {
						dAttributeValue = attr.Value
						foundD = true
						break
					}
				}

				if foundD {
					// An empty 'd' attribute is valid (results in no drawing).
					// ParseSVGPath is expected to handle empty strings gracefully (e.g., return empty slice).
					if dAttributeValue == "" {
						continue // Skip to next token if path data is empty
					}

					// Parse this path data string using the previously defined function.
					beziersFromPath, pathErr := ParseSVGPath(dAttributeValue)
					if pathErr != nil {
						// If one path fails to parse (e.g., contains an unsupported arc command),
						// this function will return that error.
						// Modify here if you prefer to skip problematic paths and collect others.
						return nil, fmt.Errorf("error parsing path data for d='%s': %w", dAttributeValue, pathErr)
					}
					allBeziers = append(allBeziers, beziersFromPath...)
				}
			}
		}
	}

	return allBeziers, nil
}
