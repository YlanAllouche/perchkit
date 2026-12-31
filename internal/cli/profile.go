package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type profile struct {
	ManagementURL  string            `json:"managementUrl,omitempty"`
	MixedURL       string            `json:"mixedUrl,omitempty"`
	FunnelHosts    []string          `json:"funnelHosts,omitempty"`
	BudgetName     string            `json:"budgetName,omitempty"`
	NavigationLogs string            `json:"navigationLogs"`
	Region         string            `json:"region"`
	Bucket         string            `json:"bucket"`
	Table          string            `json:"table"`
	URL            string            `json:"url"`
	DistributionID string            `json:"distributionId"`
	AWSProfile     string            `json:"awsProfile"`
	TailnetURL     string            `json:"tailnetUrl"`
	AppRoleARN     string            `json:"appRoleArn"`
	AppRoles       map[string]string `json:"appRoles"`
	DefaultAccess  string            `json:"defaultAccess"`
}

func configPath() (string, error) {
	if file := os.Getenv("PERCHKIT_CONFIG"); file != "" {
		return file, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "perchkit", "config.json"), nil
}

func loadProfile(file string) (profile, error) {
	var p profile
	raw, err := os.ReadFile(file)
	if err != nil {
		return p, fmt.Errorf("load %s (see perchkit init): %w", file, err)
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, fmt.Errorf("profile: %w", err)
	}
	if p.ManagementURL != "" {
		endpoint, err := managementOrigin(p.ManagementURL)
		return profile{ManagementURL: endpoint}, err
	}
	if p.Bucket == "" || p.Region == "" || p.Table == "" {
		return p, errors.New("profile requires bucket, region and table")
	}
	if p.DefaultAccess == "" {
		p.DefaultAccess = "public"
	}
	p.URL = strings.TrimRight(p.URL, "/")
	p.TailnetURL = strings.TrimRight(p.TailnetURL, "/")
	p.MixedURL = strings.TrimRight(p.MixedURL, "/")
	for _, u := range []string{p.URL, p.TailnetURL, p.MixedURL} {
		if u == "" {
			continue
		}
		parsed, err := url.Parse(u)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.User != nil || parsed.Fragment != "" {
			return p, errors.New("url, tailnetUrl and mixedUrl must be HTTPS origins without a path")
		}
	}
	return p, nil
}

func initProfile(file, target string) error {
	if file == "" {
		return errors.New("usage: perchkit init --config-file <profile.json>")
	}
	p, err := loadProfile(file)
	if err != nil {
		return err
	}
	return saveProfile(target, p)
}

func saveProfile(target string, p profile) error {
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	var settings any = p
	if p.ManagementURL != "" {
		settings = map[string]string{"managementUrl": p.ManagementURL}
	}
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(target), ".profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err = temp.Write(append(b, '\n')); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}

type options map[string]string

func parse(args []string) (options, []string, error) {
	opts := make(options)
	var pos []string
	for i := 0; i < len(args); i++ {
		s := args[i]
		if !strings.HasPrefix(s, "--") {
			pos = append(pos, s)
			continue
		}
		key, value, has := strings.Cut(s[2:], "=")
		switch key {
		case "help", "json", "dry-run", "spa", "denied", "no-build", "trust-shared-origin":
			if has {
				return nil, nil, fmt.Errorf("--%s does not take a value", key)
			}
			value = "true"
		case "output", "api", "name", "access", "version", "expires", "config-file", "id", "label", "display-name", "recipient", "max-uses", "since", "limit", "host", "allow":
			if !has {
				if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
					return nil, nil, fmt.Errorf("--%s needs a value", key)
				}
				i++
				value = args[i]
			}
			if value == "" {
				return nil, nil, fmt.Errorf("--%s cannot be empty", key)
			}
		default:
			return nil, nil, fmt.Errorf("unknown option --%s", key)
		}
		opts[key] = value
	}
	return opts, pos, nil
}

func relativeTime(s string, future bool) (int64, error) {
	if s == "" {
		return 0, nil
	}
	if strings.HasSuffix(s, "d") {
		n, err := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if err != nil || n < 1 || n > 36500 {
			return 0, errors.New("invalid duration in days")
		}
		s = fmt.Sprintf("%dh", n*24)
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < time.Second {
		return 0, errors.New("invalid duration, e.g. 10m, 24h or 7d")
	}
	if !future {
		d = -d
	}
	return time.Now().Add(d).Unix(), nil
}

// Reject options that the command would otherwise silently ignore, especially
// expiry, access and recipient restrictions.
func validateOptions(command string, opts options) error {
	accepted := map[string]string{
		"init":     "config-file",
		"grant":    "trust-shared-origin",
		"transfer": "id",
		"deploy":   "name access host allow expires spa output api dry-run no-build",
		"rollback": "version",
		"expire":   "expires",
		"share":    "recipient label display-name expires max-uses",
		"revoke":   "id",
		"access":   "access allow expires host",
		"logs":     "since",
		"activity": "since limit denied",
		"audit":    "since limit",
		"stats":    "since limit denied",
	}
	for name := range opts {
		if name == "json" {
			continue
		}
		if !strings.Contains(" "+accepted[command]+" ", " "+name+" ") {
			return fmt.Errorf("--%s is not supported by %s", name, command)
		}
	}
	return nil
}
