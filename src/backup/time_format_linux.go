package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var percentTimeLayouts = map[byte]string{
	'Y': "2006",
	'y': "06",
	'm': "01",
	'd': "02",
	'H': "15",
	'I': "03",
	'M': "04",
	'S': "05",
	'F': "2006-01-02",
	'T': "15:04:05",
}

// Each boundary between parts marks a %N in the format.
type backupNamePattern []string

func (pattern backupNamePattern) name(sequence int) string {
	if len(pattern) > 1 {
		return strings.Join(pattern, strconv.Itoa(sequence))
	}
	if sequence == 0 {
		return pattern[0]
	}
	return pattern[0] + "." + strconv.Itoa(sequence)
}

func backupName(base string, opts options, now time.Time) (backupNamePattern, error) {
	pattern, err := formatTime(opts.timeFormat, opts.timeZone, now)
	if err != nil {
		return nil, err
	}
	stamp := pattern.name(0)
	if stamp == "" || strings.ContainsAny(opts.separator+stamp, "/\x00") {
		return nil, errors.New("the time suffix must be nonempty and neither the suffix nor the separator can contain a slash or NUL")
	}
	pattern[0] = base + opts.separator + pattern[0]
	return pattern, nil
}

func formatTime(format, zone string, now time.Time) (backupNamePattern, error) {
	location, err := time.LoadLocation(zone)
	if err != nil {
		return nil, fmt.Errorf("invalid time zone %q: %w", zone, err)
	}
	return formatTimeParts(format, now.In(location))
}

func formatTimeParts(format string, now time.Time) (backupNamePattern, error) {
	if !strings.Contains(format, "%") {
		return backupNamePattern{now.Format(format)}, nil
	}
	var parts backupNamePattern
	var part strings.Builder
	for {
		literal, rest, found := strings.Cut(format, "%")
		part.WriteString(literal)
		if !found {
			return append(parts, part.String()), nil
		}
		if rest == "" {
			return nil, errors.New("incomplete time directive at the end of the format. Use %% for a literal percent sign")
		}
		switch code := rest[0]; code {
		case '%':
			part.WriteByte('%')
		case 'N':
			parts = append(parts, part.String())
			part.Reset()
		default:
			layout, ok := percentTimeLayouts[code]
			if !ok {
				return nil, fmt.Errorf("unsupported time directive %q", "%"+rest[:1])
			}
			part.WriteString(now.Format(layout))
		}
		format = rest[1:]
	}
}
