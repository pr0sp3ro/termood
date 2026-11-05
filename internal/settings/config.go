// Package settings loads the configuration file and resolves the data paths.
package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Moods      []string   `toml:"moods"`
	Categories []Category `toml:"categories"`
}

type Category struct {
	ID    string `toml:"id"`
	Name  string `toml:"name"`
	Items []Item `toml:"items"`
}

type Item struct {
	ID   string `toml:"id"`
	Name string `toml:"name"`
}

const defaultConfig = `# Names are editable. Keep exactly five moods, ordered from worst to best.
moods = ["Awful", "Bad", "Okay", "Good", "Great"]

# IDs are permanent. Rename labels with "name", reorder array elements,
# or remove items/categories to archive them. Item IDs are unique per category.
# Restart Termood after editing this file.

[[categories]]
id = "emotions"
name = "Emotions"
items = [
  { id = "calm", name = "Calm" },
  { id = "grateful", name = "Grateful" },
  { id = "happy", name = "Happy" },
  { id = "excited", name = "Excited" },
  { id = "anxious", name = "Anxious" },
  { id = "sad", name = "Sad" },
  { id = "angry", name = "Angry" },
  { id = "tired", name = "Tired" },
]

[[categories]]
id = "sleep"
name = "Sleep"
items = [
  { id = "good-sleep", name = "Good sleep" },
  { id = "poor-sleep", name = "Poor sleep" },
  { id = "nap", name = "Nap" },
]

[[categories]]
id = "health"
name = "Health"
items = [
  { id = "walk", name = "Walk" },
  { id = "workout", name = "Workout" },
  { id = "headache", name = "Headache" },
  { id = "sick", name = "Sick" },
]

[[categories]]
id = "hobbies"
name = "Hobbies"
items = [
  { id = "reading", name = "Reading" },
  { id = "gaming", name = "Gaming" },
  { id = "music", name = "Music" },
  { id = "cooking", name = "Cooking" },
]

[[categories]]
id = "growth"
name = "Growth"
items = [
  { id = "learning", name = "Learning" },
  { id = "meditation", name = "Meditation" },
  { id = "journaling", name = "Journaling" },
]

[[categories]]
id = "social"
name = "Social"
items = [
  { id = "friends", name = "Friends" },
  { id = "family", name = "Family" },
  { id = "date", name = "Date" },
  { id = "going-out", name = "Going out" },
  { id = "alone", name = "Alone" },
]

[[categories]]
id = "food"
name = "Food"
items = [
  { id = "homemade", name = "Homemade" },
  { id = "takeout", name = "Takeout" },
  { id = "sweets", name = "Sweets" },
]

[[categories]]
id = "bad-habits"
name = "Bad habits"
items = [
  { id = "smoking", name = "Smoking" },
  { id = "alcohol", name = "Alcohol" },
  { id = "doomscrolling", name = "Doomscrolling" },
]
`

func AppPaths() (configPath string, databasePath string, err error) {
	var home string
	home, err = os.UserHomeDir()

	if err != nil {
		return "", "", err
	}

	var configDir string = os.Getenv("XDG_CONFIG_HOME")

	if configDir == "" {
		configDir = filepath.Join(home, ".config")
	}

	var dataDir string = os.Getenv("XDG_DATA_HOME")

	if dataDir == "" {
		dataDir = filepath.Join(home, ".local", "share")
	}

	if !filepath.IsAbs(configDir) || !filepath.IsAbs(dataDir) {
		return "", "", errors.New("XDG_CONFIG_HOME and XDG_DATA_HOME must be absolute paths")
	}

	configPath = filepath.Join(configDir, "termood", "config.toml")
	databasePath = filepath.Join(dataDir, "termood", "termood.db")

	return configPath, databasePath, nil
}

func LoadConfig(path string) (Config, error) {
	var err error
	var config Config
	err = os.MkdirAll(filepath.Dir(path), 0700)

	if err != nil {
		return config, err
	}

	var file *os.File
	file, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)

	if err == nil {
		var writeErr error
		_, writeErr = file.WriteString(defaultConfig)
		var closeErr error = file.Close()
		err = errors.Join(writeErr, closeErr)

		if err != nil {
			return config, err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return config, err
	}

	var data []byte
	data, err = os.ReadFile(path)

	if err != nil {
		return config, err
	}

	var decoder *toml.Decoder = toml.NewDecoder(strings.NewReader(string(data))).DisallowUnknownFields()
	err = decoder.Decode(&config)

	if err != nil {
		return config, fmt.Errorf("invalid configuration in %s: %w", path, err)
	}

	err = config.Validate()

	if err != nil {
		return config, fmt.Errorf("invalid configuration in %s: %w", path, err)
	}

	return config, nil
}

func (config Config) Validate() error {
	if len(config.Moods) != 5 {
		return errors.New("moods must contain exactly five names, from worst to best")
	}

	for _, mood := range config.Moods {
		if !validLabel(mood) {
			return errors.New("mood names must be nonempty single-line text without control characters")
		}
	}

	var idPattern *regexp.Regexp = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	var seenCategories = make(map[string]bool)

	for _, category := range config.Categories {
		if !idPattern.MatchString(category.ID) || seenCategories[category.ID] || !validLabel(category.Name) {
			return fmt.Errorf("category %q needs a unique lowercase ID and a nonempty single-line name", category.ID)
		}

		seenCategories[category.ID] = true
		var seenItems = make(map[string]bool)

		for _, item := range category.Items {
			if !idPattern.MatchString(item.ID) || seenItems[item.ID] || !validLabel(item.Name) {
				return fmt.Errorf("item %q in %q needs a unique lowercase ID and a nonempty single-line name", item.ID, category.ID)
			}

			seenItems[item.ID] = true
		}
	}

	return nil
}

func validLabel(value string) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsFunc(value, unicode.IsControl)
}
