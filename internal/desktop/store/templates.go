package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sivaprasadreddy/progen/internal/desktop/config"
)

const templatesFileName = "templates.json"

// Template is a named, saved selection of the wizard's options.
type Template struct {
	ID            string                        `json:"id"`
	Name          string                        `json:"name"`
	Configuration config.GeneratorConfiguration `json:"configuration"`
	UpdatedAt     time.Time                     `json:"updatedAt"`
}

type templateFile struct {
	Templates []Template `json:"templates"`
}

// TemplateService stores the user's templates in templates.json in a
// directory of its own, the app's user data directory.
type TemplateService struct {
	// dir returns the directory of templates.json.
	dir func() (string, error)
	mu  sync.Mutex
}

// NewTemplateService returns a service that keeps templates.json in the
// directory dir returns.
func NewTemplateService(dir func() (string, error)) *TemplateService {
	return &TemplateService{dir: dir}
}

// List returns the saved templates in the order they were saved: the starter
// templates until the user first saves or deletes one. Updating a template
// keeps its place; new templates go at the end.
func (s *TemplateService) List() ([]Template, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// Save stores template and returns it as saved. A template without an ID is
// added as a new template; one with an ID replaces the saved template of
// that ID. Names are unique, ignoring case.
func (s *TemplateService) Save(template Template) (Template, error) {
	template.Name = strings.TrimSpace(template.Name)
	if template.Name == "" {
		return Template{}, errors.New("template name is required")
	}
	if err := config.Validate(template.Configuration); err != nil {
		return Template{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	templates, err := s.load()
	if err != nil {
		return Template{}, err
	}
	for _, existing := range templates {
		if existing.ID != template.ID && strings.EqualFold(existing.Name, template.Name) {
			return Template{}, fmt.Errorf("a template named %q already exists", existing.Name)
		}
	}

	template.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	if template.ID == "" {
		if template.ID, err = newTemplateID(); err != nil {
			return Template{}, err
		}
		templates = append(templates, template)
	} else {
		index := slices.IndexFunc(templates, func(t Template) bool { return t.ID == template.ID })
		if index < 0 {
			return Template{}, fmt.Errorf("template %q no longer exists", template.Name)
		}
		templates[index] = template
	}
	if err := s.store(templates); err != nil {
		return Template{}, err
	}
	return template, nil
}

// Delete removes the template with id. Deleting a template that no longer
// exists is not an error.
func (s *TemplateService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	templates, err := s.load()
	if err != nil {
		return err
	}
	remaining := slices.DeleteFunc(templates, func(t Template) bool { return t.ID == id })
	return s.store(remaining)
}

func (s *TemplateService) path() (string, error) {
	dir, err := s.dir()
	if err != nil {
		return "", fmt.Errorf("find templates directory: %w", err)
	}
	return filepath.Join(dir, templatesFileName), nil
}

func (s *TemplateService) load() ([]Template, error) {
	path, err := s.path()
	if err != nil {
		return nil, err
	}
	var data json.RawMessage
	found, err := readJSONFile(path, &data)
	if err != nil {
		return nil, fmt.Errorf("read templates: %w", err)
	}
	if !found {
		// Before the user's first change, the starter templates. The first
		// save or delete writes them to templates.json with that change, so
		// from then on they are the user's to update or delete.
		return append(originalStarterTemplates(), newStarterTemplates()...), nil
	}
	if data[0] == '[' || string(data) == "null" {
		var templates []Template
		if err := json.Unmarshal(data, &templates); err != nil {
			return nil, fmt.Errorf("read templates: %w", err)
		}
		// Old files already reflect any changes to the original starters.
		for _, starter := range newStarterTemplates() {
			if !slices.ContainsFunc(templates, func(t Template) bool {
				return t.ID == starter.ID || strings.EqualFold(t.Name, starter.Name)
			}) {
				templates = append(templates, starter)
			}
		}
		return templates, nil
	}
	var file templateFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("read templates: %w", err)
	}
	if file.Templates == nil {
		return nil, errors.New("read templates: expected a templates array")
	}
	return file.Templates, nil
}

func (s *TemplateService) store(templates []Template) error {
	path, err := s.path()
	if err != nil {
		return err
	}
	if err := writeJSONFile(path, templateFile{Templates: templates}); err != nil {
		return fmt.Errorf("save templates: %w", err)
	}
	return nil
}

func originalStarterTemplates() []Template {
	return []Template{
		builtInTemplate("starter-rest-api", "REST API", config.FrontendNone, false),
		builtInTemplate("starter-thymeleaf-htmx", "Thymeleaf + HTMX", config.FrontendThymeleaf, true),
		builtInTemplate("starter-angular", "Angular", config.FrontendAngular, false),
	}
}

func newStarterTemplates() []Template {
	jte := builtInTemplate("example-jte-htmx", "JTE + HTMX", config.FrontendJTE, true)
	jte.Configuration.Project.BuildTool = config.BuildToolGradle
	jte.Configuration.Features = []config.Feature{config.FeatureSecurity}

	react := builtInTemplate("example-react-jwt", "React + JWT", config.FrontendReact, false)
	react.Configuration.Features = []config.Feature{config.FeatureSecurity}

	mybatis := builtInTemplate("example-mybatis-jwt", "MyBatis-Plus + JWT", config.FrontendNone, false)
	mybatis.Configuration.Database.Engine = config.DatabaseMySQL
	mybatis.Configuration.Database.PersistenceFramework = config.PersistenceMyBatisPlus
	mybatis.Configuration.Features = []config.Feature{config.FeatureSecurity}

	axelix := builtInTemplate("example-modulith-axelix", "Spring Modulith + Axelix", config.FrontendNone, false)
	axelix.Configuration.Features = []config.Feature{config.FeatureSpringModulith, config.FeatureAxelix}

	return []Template{jte, react, mybatis, axelix}
}

func builtInTemplate(id, name string, frontend config.FrontendType, htmx bool) Template {
	return Template{
		ID:   id,
		Name: name,
		Configuration: config.GeneratorConfiguration{
			Project: config.ProjectSettings{
				AppName:     "demo",
				AppVersion:  "1.0.0",
				GroupID:     "dev.sivalabs",
				ArtifactID:  "demo",
				PackageName: "dev.sivalabs.demo",
				BuildTool:   config.BuildToolMaven,
				TaskRunner:  config.TaskRunnerMise,
			},
			Frontend: config.FrontendSettings{Type: frontend, HTMX: htmx},
			Database: config.DatabaseSettings{
				Engine:               config.DatabasePostgreSQL,
				MigrationTool:        config.MigrationFlyway,
				PersistenceFramework: config.PersistenceSpringDataJPA,
			},
			Features: []config.Feature{},
			AIModels: []config.AIModel{},
		},
	}
}

func newTemplateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("create template ID: %w", err)
	}
	return hex.EncodeToString(b), nil
}
