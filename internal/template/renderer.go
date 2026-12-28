package template

import (
	"bytes"
	"fmt"
	htmltmpl "html/template"
	"os"
	"path/filepath"
	"strings"
	texttmpl "text/template"

	"auto-email/internal/recipients"
)

// RenderedEmail contains the rendered subject, body, and content format for one recipient.
type RenderedEmail struct {
	Subject string
	Body    string
	IsHTML  bool
}

// Renderer renders an email subject and body using Go templates.
type Renderer struct {
	subjectTmpl *texttmpl.Template
	textBody    *texttmpl.Template
	htmlBody    *htmltmpl.Template
	isHTML      bool
}

// NewRenderer loads the body template file and compiles both subject and body templates.
func NewRenderer(templatePath, subjectPattern string) (*Renderer, error) {
	bodyBytes, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("read template %q: %w", templatePath, err)
	}

	ext := strings.ToLower(filepath.Ext(templatePath))
	isHTML := ext == ".html" || ext == ".htm"

	r, err := NewRendererFromString(string(bodyBytes), subjectPattern, isHTML)
	if err != nil {
		return nil, fmt.Errorf("template %q: %w", templatePath, err)
	}
	return r, nil
}

// NewRendererFromString compiles inline subject and body templates.
func NewRendererFromString(body, subjectPattern string, isHTML bool) (*Renderer, error) {
	subjTmpl, err := texttmpl.New("subject").Option("missingkey=zero").Parse(subjectPattern)
	if err != nil {
		return nil, fmt.Errorf("parse subject template: %w", err)
	}

	r := &Renderer{
		subjectTmpl: subjTmpl,
		isHTML:      isHTML,
	}

	if isHTML {
		r.htmlBody, err = htmltmpl.New("body").Option("missingkey=zero").Parse(body)
	} else {
		r.textBody, err = texttmpl.New("body").Option("missingkey=zero").Parse(body)
	}
	if err != nil {
		return nil, fmt.Errorf("parse body template: %w", err)
	}

	return r, nil
}

// Render executes the subject and body templates for the given recipient.
func (r *Renderer) Render(rec recipients.Recipient) (RenderedEmail, error) {
	var subjBuf bytes.Buffer
	if err := r.subjectTmpl.Execute(&subjBuf, rec); err != nil {
		return RenderedEmail{}, fmt.Errorf("render subject for %s: %w", rec.Email, err)
	}

	var bodyBuf bytes.Buffer
	var err error
	if r.isHTML {
		err = r.htmlBody.Execute(&bodyBuf, rec)
	} else {
		err = r.textBody.Execute(&bodyBuf, rec)
	}
	if err != nil {
		return RenderedEmail{}, fmt.Errorf("render body for %s: %w", rec.Email, err)
	}

	return RenderedEmail{
		Subject: strings.TrimSpace(subjBuf.String()),
		Body:    bodyBuf.String(),
		IsHTML:  r.isHTML,
	}, nil
}
