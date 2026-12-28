package ui

import (
	"fmt"
	"net/url"
	"runtime"
	"runtime/debug"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// projectURL is Stillwater's home page; bug reports go to its issue tracker.
const projectURL = "https://github.com/heyjdp/stillwater"

// buildDetails describes the running build, for the About dialog and bug
// reports. It holds no feed URLs, titles or other personal data.
type buildDetails struct {
	Version  string // from -ldflags (git describe), or "dev"
	Commit   string // VCS revision, shortened; "-modified" if the tree was dirty
	Built    string // VCS commit time
	Go       string
	Platform string // GOOS/GOARCH
	Fyne     string // fyne.io/fyne/v2 module version
}

// readBuildDetails gathers the build's details. version is main.version, passed
// in as App.Version; info/ok come from debug.ReadBuildInfo. Kept pure (no
// globals) so it is tested without a window.
func readBuildDetails(version string, info *debug.BuildInfo, ok bool) buildDetails {
	d := buildDetails{
		Version:  version,
		Go:       runtime.Version(),
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
	}
	if d.Version == "" {
		d.Version = "dev"
	}
	if !ok || info == nil {
		return d
	}
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			d.Commit = s.Value
			if len(d.Commit) > 12 {
				d.Commit = d.Commit[:12]
			}
		case "vcs.time":
			d.Built = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if modified && d.Commit != "" { // "-modified" alone would say nothing
		d.Commit += "-modified"
	}
	for _, dep := range info.Deps {
		if dep.Path == "fyne.io/fyne/v2" {
			d.Fyne = dep.Version
		}
	}
	return d
}

// String formats the details as plain text to paste into a bug report.
func (d buildDetails) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Stillwater %s\n", d.Version)
	if d.Commit != "" {
		fmt.Fprintf(&b, "Commit: %s", d.Commit)
		if d.Built != "" {
			fmt.Fprintf(&b, " (%s)", d.Built)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Platform: %s, %s", d.Platform, d.Go)
	if d.Fyne != "" {
		fmt.Fprintf(&b, ", Fyne %s", d.Fyne)
	}
	b.WriteString("\n")
	return b.String()
}

// issueURL is a new-issue link with the build details already in its body.
func issueURL(details string) string {
	body := "**What happened?**\n\n\n**What did you expect?**\n\n\n**Steps to reproduce**\n\n\n" +
		"**Build**\n```\n" + details + "```\n" +
		"(Please don't paste feed URLs or other personal details you'd rather keep private.)\n"
	return projectURL + "/issues/new?body=" + url.QueryEscape(body)
}

// aboutDetails returns the running build's details.
func (u *App) aboutDetails() buildDetails {
	info, ok := debug.ReadBuildInfo()
	return readBuildDetails(u.Version, info, ok)
}

// showAbout shows Stillwater's version and build, with buttons to copy the
// details and to open a bug report that already contains them. Reached from the
// Help menu (and, on macOS, the "About Stillwater" application-menu item).
func (u *App) showAbout() {
	text := u.aboutDetails().String()

	title := widget.NewLabelWithStyle("Stillwater", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	tagline := widget.NewLabelWithStyle("A calm desktop feed reader.", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})
	info := widget.NewLabel(strings.TrimSpace(text))
	info.TextStyle = fyne.TextStyle{Monospace: true}
	info.Wrapping = fyne.TextWrapBreak
	note := widget.NewLabelWithStyle("These details hold no feed URLs or other personal data.",
		fyne.TextAlignCenter, fyne.TextStyle{Italic: true})

	var copyBtn *widget.Button
	copyBtn = widget.NewButtonWithIcon("Copy details", theme.ContentCopyIcon(), func() {
		fyne.CurrentApp().Clipboard().SetContent(text)
		copyBtn.SetText("Copied")
		copyBtn.SetIcon(theme.ConfirmIcon())
	})
	reportBtn := widget.NewButtonWithIcon("Report a bug…", theme.MailComposeIcon(), func() {
		u.openURL(issueURL(text))
	})
	reportBtn.Importance = widget.HighImportance

	content := container.NewVBox(
		title,
		tagline,
		widget.NewSeparator(),
		info,
		note,
		container.NewCenter(container.NewHBox(copyBtn, reportBtn)),
	)
	dialog.NewCustom("About Stillwater", "Close", content, u.Win).Show()
}

// openURL opens a link in the browser, logging (not failing) if it can't.
func (u *App) openURL(link string) {
	v, err := url.Parse(link)
	if err == nil {
		err = fyne.CurrentApp().OpenURL(v)
	}
	if err != nil {
		fyne.LogError("could not open "+projectURL, err)
	}
}
