package loader

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	userapps "go-memcache-loader/internal/loader/proto"

	"google.golang.org/protobuf/proto"
)

var ErrInvalidRow = errors.New("invalid tsv row format")

type ParsedRow struct {
	DevType string
	DevID   string
	Lat     float64
	Lon     float64
	Apps    []uint32
}

// ParseTSVLine разбирает строку TSV и валидирует
func ParseTSVLine(line string) (*ParsedRow, error) {
	parts := strings.Split(line, "\t")
	if len(parts) != 5 {
		return nil, ErrInvalidRow
	}

	lat, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return nil, fmt.Errorf("invalid lat: %w", err)
	}

	lon, err := strconv.ParseFloat(parts[3], 64)
	if err != nil {
		return nil, fmt.Errorf("invalid lon: %w", err)
	}

	var apps []uint32
	if parts[4] != "" {
		appStrings := strings.Split(parts[4], ",")
		for _, a := range appStrings {
			id, err := strconv.ParseUint(a, 10, 32)
			if err != nil {
				return nil, fmt.Errorf("invalid app ID: %w", err)
			}
			apps = append(apps, uint32(id))
		}
	}

	return &ParsedRow{
		DevType: parts[0],
		DevID:   parts[1],
		Lat:     lat,
		Lon:     lon,
		Apps:    apps,
	}, nil
}

// SerializeUserApps сериализует структуру в protobuf []byte
func SerializeUserApps(pr *ParsedRow) ([]byte, error) {
	ua := &userapps.UserApps{
		Lat:  &pr.Lat,
		Lon:  &pr.Lon,
		Apps: pr.Apps,
	}
	return proto.Marshal(ua)
}
