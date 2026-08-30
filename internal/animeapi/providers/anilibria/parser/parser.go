package parser

import (
	"encoding/json"
	"io"
)

func ParseReleases(reader io.Reader) ([]Release, error) {
	var releases []Release
	err := json.NewDecoder(reader).Decode(&releases)
	return releases, err
}

func ParseRelease(reader io.Reader) (Release, error) {
	var release Release
	err := json.NewDecoder(reader).Decode(&release)
	return release, err
}
