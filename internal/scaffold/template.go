package scaffold

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"text/template"
)

// TemplateData holds all variables available to templates during rendering.
type TemplateData struct {
	ProjectName string
	KitName     string
	Author      string
	Description string
	TechStack   string // "go", "rust", "next", "bare"
	Date        string // YYYY-MM-DD
	Year        string // YYYY
	GoModule    string // for Go projects
	Tools       []string
	UseBeads    bool
}

// RenderTemplate renders a single template from the given filesystem.
func RenderTemplate(fsys fs.FS, templatePath string, data *TemplateData) ([]byte, error) {
	content, err := fs.ReadFile(fsys, templatePath)
	if err != nil {
		return nil, fmt.Errorf("reading template %s: %w", templatePath, err)
	}

	tmpl, err := template.New(filepath.Base(templatePath)).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("parsing template %s: %w", templatePath, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("executing template %s: %w", templatePath, err)
	}

	return buf.Bytes(), nil
}

// RenderToFile renders a template and writes the result to outputPath.
func RenderToFile(fsys fs.FS, templatePath string, data *TemplateData, outputPath string) error {
	rendered, err := RenderTemplate(fsys, templatePath, data)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", outputPath, err)
	}

	if err := os.WriteFile(outputPath, rendered, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", outputPath, err)
	}

	return nil
}
