package app

import (
	"context"
	"fmt"
	"io"

	"auto-email/internal/config"
	"auto-email/internal/mailer"
	"auto-email/internal/recipients"
	"auto-email/internal/template"
)

// Result captures the outcome for a single recipient in a batch run.
type Result struct {
	Index   int    `json:"index"`
	Total   int    `json:"total"`
	Email   string `json:"email"`
	Subject string `json:"subject,omitempty"`
	Status  string `json:"status"` // "sent", "dry_run", or "failed"
	Error   string `json:"error,omitempty"`
}

// Report summarizes a complete batch email run.
type Report struct {
	DryRun  bool     `json:"dry_run"`
	Total   int      `json:"total"`
	Sent    int      `json:"sent"`
	Failed  int      `json:"failed"`
	Results []Result `json:"results"`
}

// Runner coordinates loading recipients, rendering templates, and sending batch emails.
type Runner struct {
	cfg      config.Config
	sender   mailer.Sender
	renderer *template.Renderer
	out      io.Writer
}

// NewRunner constructs a batch Runner with all required dependencies.
func NewRunner(cfg config.Config, sender mailer.Sender, renderer *template.Renderer, out io.Writer) *Runner {
	return &Runner{
		cfg:      cfg,
		sender:   sender,
		renderer: renderer,
		out:      out,
	}
}

// Run executes the one-shot email batch and reports a summary.
func (r *Runner) Run(ctx context.Context) error {
	_, err := r.RunWithReport(ctx, nil)
	return err
}

// RunWithReport loads recipients from r.cfg.RecipientsFile and executes the batch,
// invoking onEvent after each recipient and returning a structured Report.
func (r *Runner) RunWithReport(ctx context.Context, onEvent func(Result)) (Report, error) {
	list, err := recipients.Load(r.cfg.RecipientsFile)
	if err != nil {
		return Report{}, err
	}
	return r.RunRecipients(ctx, list, onEvent)
}

// RunRecipients executes the batch against an already-parsed list of recipients.
func (r *Runner) RunRecipients(ctx context.Context, list []recipients.Recipient, onEvent func(Result)) (Report, error) {
	rep := Report{
		DryRun:  r.cfg.DryRun,
		Total:   len(list),
		Results: make([]Result, 0, len(list)),
	}

	writeLine := func(format string, args ...any) {
		if r.out != nil {
			fmt.Fprintf(r.out, format, args...)
		}
	}

	for i, rec := range list {
		if err := ctx.Err(); err != nil {
			return rep, err
		}

		res := Result{
			Index: i + 1,
			Total: len(list),
			Email: rec.Email,
		}

		rendered, err := r.renderer.Render(rec)
		if err != nil {
			rep.Failed++
			res.Status = "failed"
			res.Error = err.Error()
			writeLine("[FAIL] %s: %v\n", rec.Email, err)
			rep.Results = append(rep.Results, res)
			if onEvent != nil {
				onEvent(res)
			}
			continue
		}

		res.Subject = rendered.Subject

		if r.cfg.DryRun {
			rep.Sent++
			res.Status = "dry_run"
			writeLine("[DRY-RUN] to=%s subject=%q\n", rec.Email, rendered.Subject)
			rep.Results = append(rep.Results, res)
			if onEvent != nil {
				onEvent(res)
			}
			continue
		}

		msg := mailer.Message{
			From:    r.cfg.SMTPFrom,
			To:      rec.Email,
			Subject: rendered.Subject,
			Body:    rendered.Body,
			IsHTML:  rendered.IsHTML,
		}
		if err := r.sender.Send(ctx, msg); err != nil {
			rep.Failed++
			res.Status = "failed"
			res.Error = err.Error()
			writeLine("[FAIL] %s: %v\n", rec.Email, err)
			rep.Results = append(rep.Results, res)
			if onEvent != nil {
				onEvent(res)
			}
			continue
		}

		rep.Sent++
		res.Status = "sent"
		writeLine("[SENT] %s\n", rec.Email)
		rep.Results = append(rep.Results, res)
		if onEvent != nil {
			onEvent(res)
		}
	}

	writeLine("Summary: total=%d sent=%d failed=%d\n", rep.Total, rep.Sent, rep.Failed)
	if rep.Failed > 0 {
		return rep, fmt.Errorf("%d of %d emails failed", rep.Failed, rep.Total)
	}
	return rep, nil
}
