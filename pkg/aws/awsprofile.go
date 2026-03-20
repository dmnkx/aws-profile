package aws

import (
	"errors"
	"os"
	"strings"

	"gopkg.in/ini.v1"
)

type Profile struct {
	Name   string `ini:"profile"`
	Output string `ini:"output"`
	Region string `ini:"region"`
}

func GetProfiles() ([]Profile, error) {
	path := os.ExpandEnv("$HOME/.aws/config")

	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}

	secs := cfg.Sections()

	if secs == nil {
		return nil, errors.New("no sections found in config file")
	}

	var profiles []Profile
	for _, sec := range secs {
		var profile Profile
		if err := sec.MapTo(&profile); err != nil {
			return nil, err
		}

		name := strings.ReplaceAll(sec.Name(), "profile ", "")
		profile.Name = name

		if profile.Output == "" && profile.Region == "" {
			continue
		}

		profiles = append(profiles, profile)
	}
	return profiles, nil
}
