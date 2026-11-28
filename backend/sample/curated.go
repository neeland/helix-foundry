package sample

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// SamplesDirEnv names the directory of curated samples: ready-made drafts an
// install's owner wrote by hand or exported from another tool, each stored
// as a generation's draft with no model called, as Acme Corp's is.
//
// Each sample is one file, <name>.json:
//
//	{
//	  "title":  "South African insurance rules",
//	  "tables": ["instruments", "provisions"],
//	  "definition": { "format": "agent_bundle", "status": "done", ... }
//	}
//
// definition is an agent_bundle Definition (ontologyagent.Definition) that
// holds {{table:<name>}} for each table's source id and, when it routes
// documents, {{set}} for their set, as acme.json does. A sample whose
// definition has no {{set}} reads tables only: it is drafted from one
// connector and no document set, and needs no AI provider.
const SamplesDirEnv = "FOUNDRY_SAMPLES_DIR"

// DefaultSamplesDir is where curated samples are read from with
// SamplesDirEnv unset.
const DefaultSamplesDir = "/etc/foundry/samples"

// curatedName is a curated sample's name: its file's, without .json.
var curatedName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// Curated is one curated sample.
type Curated struct {
	Title      string          `json:"title"`
	Tables     []string        `json:"tables"`
	Definition json.RawMessage `json:"definition"`
}

func samplesDir() string {
	if dir := os.Getenv(SamplesDirEnv); dir != "" {
		return dir
	}
	return DefaultSamplesDir
}

// LoadCurated reads the curated sample called name. It is read on each call,
// so a file changed on disk is the next generation's draft.
func LoadCurated(name string) (*Curated, error) {
	if !curatedName.MatchString(name) || name == Acme {
		return nil, fmt.Errorf("no sample is called %q", name)
	}
	data, err := os.ReadFile(filepath.Join(samplesDir(), name+".json"))
	if err != nil {
		return nil, fmt.Errorf("no sample is called %q", name)
	}
	var c Curated
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("sample %s: %w", name, err)
	}
	if len(c.Tables) == 0 || len(c.Definition) == 0 {
		return nil, fmt.Errorf("sample %s names no tables or holds no definition", name)
	}
	if c.Title == "" {
		c.Title = name
	}
	return &c, nil
}

// Info is what a generation needs to know of a sample before it is queued.
type Info struct {
	// Title is the generation's title.
	Title string
	// Tables are the tables the sample needs synced, from one connector.
	Tables []string
	// Documents says the sample's draft routes documents: it is drafted
	// with one document set, and needs the AI provider that reads them.
	Documents bool
}

// Describe returns the sample called name: Acme Corp, or a curated sample.
func Describe(name string) (Info, error) {
	if name == Acme {
		return Info{Title: Title, Tables: slices.Clone(Tables), Documents: true}, nil
	}
	c, err := LoadCurated(name)
	if err != nil {
		return Info{}, err
	}
	return Info{Title: c.Title, Tables: slices.Clone(c.Tables), Documents: strings.Contains(string(c.Definition), "{{set}}")}, nil
}

// curatedDraft fills a curated sample's placeholders, as Draft does Acme's.
func curatedDraft(name string, sources map[string]string, set string) (json.RawMessage, error) {
	c, err := LoadCurated(name)
	if err != nil {
		return nil, err
	}
	pairs := []string{}
	if set != "" {
		pairs = append(pairs, "{{set}}", set)
	}
	for _, t := range c.Tables {
		if sources[t] == "" {
			return nil, fmt.Errorf("the sample's table %s is missing", t)
		}
		pairs = append(pairs, "{{table:"+t+"}}", sources[t])
	}
	def := strings.NewReplacer(pairs...).Replace(string(c.Definition))
	if left := placeholder.FindString(def); left != "" {
		return nil, fmt.Errorf("the sample's draft names %s, which nothing fills", left)
	}
	return json.RawMessage(def), nil
}
