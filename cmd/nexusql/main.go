package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/knnedy/nexusql/internal/config"
	_ "github.com/knnedy/nexusql/internal/db/mysql"
	_ "github.com/knnedy/nexusql/internal/db/postgres"
	_ "github.com/knnedy/nexusql/internal/db/sqlite"
	"github.com/knnedy/nexusql/internal/lifecycle"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/selfupdate"
	"github.com/knnedy/nexusql/internal/server"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
)

// Version is set at build time via -ldflags "-X main.Version=..."
// (see .goreleaser.yaml). Defaults to "dev" for local builds.
var Version = "dev"

const wordmark = `
███╗   ██╗███████╗██╗  ██╗██╗   ██╗███████╗ ██████╗ ██╗
████╗  ██║██╔════╝╚██╗██╔╝██║   ██║██╔════╝██╔═══██╗██║
██╔██╗ ██║█████╗   ╚███╔╝ ██║   ██║███████╗██║   ██║██║
██║╚██╗██║██╔══╝   ██╔██╗ ██║   ██║╚════██║██║▄▄ ██║██║
██║ ╚████║███████╗██╔╝ ██╗╚██████╔╝███████║╚██████╔╝███████╗
╚═╝  ╚═══╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝ ╚══▀▀═╝ ╚══════╝`

// printBanner writes through lipgloss, which drops the colors where out cannot show them.
func printBanner(out io.Writer, cfg config.Config, link string, opened bool) {
	teal := lipgloss.Color("#5DCAA5")
	coral := lipgloss.Color("#D85A30")
	textPrimary := lipgloss.Color("#F0EFEA")
	textSecondary := lipgloss.Color("#8A8A86")
	textTertiary := lipgloss.Color("#606060")

	logo := lipgloss.NewStyle().Foreground(teal).Render(wordmark)

	version := lipgloss.NewStyle().Foreground(textTertiary).Render("v" + Version)

	tagline := lipgloss.NewStyle().Foreground(textSecondary).
		Render("local-first SQL data studio")

	url := lipgloss.NewStyle().Bold(true).Foreground(textPrimary).Render(link)

	mode := "production"
	modeColor := teal
	if cfg.IsDev {
		mode = "development"
		modeColor = coral
	}
	modeStyled := lipgloss.NewStyle().Foreground(modeColor).Render(mode)

	label := lipgloss.NewStyle().Foreground(textTertiary)

	lipgloss.Fprintln(out, logo)
	lipgloss.Fprintln(out)
	lipgloss.Fprintf(out, "  %s   %s\n", version, tagline)
	if opened {
		url += label.Render("  opened in your browser")
	}
	lipgloss.Fprintf(out, "  %s  %s\n", label.Render("running at"), url)
	lipgloss.Fprintf(out, "  %s        %s\n", label.Render("mode"), modeStyled)
	if cfg.IsDev {
		lipgloss.Fprintf(out, "  %s         %s\n", label.Render("api"), lipgloss.NewStyle().Foreground(textSecondary).Render(cfg.URL("/")))
	}
	if cfg.Fingerprint != "" {
		lipgloss.Fprintf(out, "  %s %s\n", label.Render("certificate"), lipgloss.NewStyle().Foreground(textSecondary).
			Render("SHA-256 "+cfg.Fingerprint))
	}
	if cfg.Expose {
		warn := lipgloss.NewStyle().Bold(true).Foreground(coral)
		lipgloss.Fprintf(out, "  %s     %s\n", label.Render("exposed"),
			warn.Render("anyone with this URL has full access to the connected database"))
	}
	lipgloss.Fprintln(out)
}

// options are the command line's flags, frozen for 1.x (TestTheCommandLineIsFrozen).
type options struct {
	host, port, tlsCert, tlsKey, sqliteDir *string
	expose, keychain, browser, version     *bool
	queryTimeout                           *time.Duration
}

func defineFlags(fs *flag.FlagSet) options {
	return options{
		host:         fs.String("host", "", "network interface to bind (default 127.0.0.1)"),
		port:         fs.String("port", "", "TCP port for the web server (default 7080)"),
		expose:       fs.Bool("expose", false, "allow a non-loopback -host; served over HTTPS with a new access token each run"),
		tlsCert:      fs.String("tls-cert", "", "HTTPS certificate file (PEM); with -expose and no certificate, NexusQL makes one"),
		tlsKey:       fs.String("tls-key", "", "private key file (PEM) for -tls-cert"),
		sqliteDir:    fs.String("sqlite-dir", "", "only open SQLite files in this directory (needed for SQLite when exposed)"),
		queryTimeout: fs.Duration("query-timeout", studio.DefaultQueryTimeout, "longest a single database statement may run"),
		keychain:     fs.Bool("keychain", true, "keep saved passwords in the OS keychain; false keeps them in projects.json"),
		browser:      fs.Bool("browser", true, "open the browser when NexusQL starts (with -expose, only on a file given to open)"),
		version:      fs.Bool("version", false, "print version and exit"),
	}
}

func usage(fs *flag.FlagSet) {
	fmt.Fprint(fs.Output(), "Usage: nexusql [flags]   start the studio\n"+
		"       nexusql ./app.db  start it on a SQLite file (flags may follow the file)\n"+
		"       nexusql quit      stop the one that is running\n"+
		"       nexusql update    replace this binary with the latest release\n"+
		"       nexusql uninstall remove NexusQL, and your saved projects if you say so\n\nFlags:\n")
	fs.PrintDefaults()
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "update":
			os.Exit(runUpdate(context.Background(), os.Stdout, selfupdate.GitHub()))
		case "add-launcher": // install.sh runs it; not in the usage text
			os.Exit(runAddLauncher(os.Stdout))
		case "quit":
			os.Exit(runQuit(context.Background(), os.Stdout, os.Args[2:]))
		case "uninstall":
			exe, err := executable()
			if err != nil {
				log.Fatal(err)
			}
			os.Exit(runUninstall(uninstaller{in: os.Stdin, out: os.Stdout, exe: exe,
				secrets: projects.Keychain(), removeExe: removeExe, underSudo: underSudo()}))
		}
	}
	exe, exeErr := executable() // now: an update moves the running file aside
	if exeErr == nil {
		selfupdate.Cleanup(exe)
	}
	again := wasRestarted()

	o := defineFlags(flag.CommandLine)
	flag.Usage = func() { usage(flag.CommandLine) }
	flag.Parse()
	// A word the server does not know must not start it: `nexusql udpate` would otherwise run.
	var file string
	if flag.NArg() > 0 {
		if !isFileArg(flag.Arg(0)) {
			fmt.Fprintf(os.Stderr, "nexusql: unknown command %q (commands: quit, update, uninstall, or a SQLite file to open)\n", flag.Arg(0))
			os.Exit(2)
		}
		file = flag.Arg(0)
		_ = flag.CommandLine.Parse(flag.Args()[1:]) // flags after the file; bad ones exit
		if flag.NArg() > 0 {
			fmt.Fprintln(os.Stderr, "nexusql: open one file at a time")
			os.Exit(2)
		}
	}

	if *o.version {
		fmt.Println("nexusql", Version)
		return
	}

	cfg, err := config.Load(config.Flags{Host: *o.host, Port: *o.port, Expose: *o.expose, SQLiteDir: *o.sqliteDir, StateDir: stateDir(),
		TLSCert: *o.tlsCert, TLSKey: *o.tlsKey})
	if err != nil {
		log.Fatal(err)
	}

	var secrets projects.Secrets
	if *o.keychain {
		secrets = projects.Keychain()
	}
	proj, err := projects.NewStore(secrets)
	if err != nil {
		log.Fatalf("failed to initialise project store: %v", err)
	}

	// Whoever holds an exposed server's link may use the database, not stop or replace the server.
	var app *lifecycle.Manager
	if !cfg.Expose && !cfg.IsDev && exeErr == nil {
		app = lifecycle.New(lifecycle.Options{Version: Version, Exe: exe, File: updatesFile(), Updater: selfupdate.GitHub()})
	}

	opts := server.Options{
		Addr:         cfg.Addr(),
		IsDev:        cfg.IsDev,
		Token:        cfg.Token,
		Expose:       cfg.Expose,
		TLS:          cfg.TLS,
		QueryTimeout: *o.queryTimeout,
		Files:        cfg.Files,
		SampleDir:    sampleDir(),
		Version:      Version,
		Session:      session.NewStore(),
		Projects:     proj,
	}
	if app != nil {
		opts.App = app
	}
	srv := server.New(opts)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if app != nil {
		go func() { <-app.Done(); stop() }()
	}

	// The port comes first: the browser gets the access token only once this server holds it.
	listenErr := srv.Listen()
	running := listenErr != nil && !cfg.Expose && server.Running(ctx, cfg.Addr(), cfg.Token)
	if listenErr != nil && !running {
		fmt.Fprintln(os.Stderr, "nexusql:", portError(cfg, listenErr))
		notifyFromMenu("NexusQL did not start", portError(cfg, listenErr))
		os.Exit(1)
	}

	var open string
	if file != "" {
		if open, err = srv.OpenFile(ctx, file); err != nil {
			fmt.Fprintln(os.Stderr, "nexusql:", openError(file, err))
			os.Exit(1)
		}
	}
	shown, opened := startupLinks(cfg, open, *o.browser)
	if running {
		fmt.Println("NexusQL is already running at", shown)
		if opened != "" {
			openBrowser(cfg.Addr(), opened)
		}
		return
	}
	lipgloss.EnableLegacyWindowsANSI(os.Stdout) // cmd.exe prints color codes as text until asked
	printBanner(os.Stdout, cfg, shown, opened != "" && !again)
	if opened != "" && !again {
		go openBrowser(cfg.Addr(), opened)
	}
	if err := server.Run(ctx, srv); err != nil {
		log.Fatalf("server error: %v", err)
	}

	if app != nil && app.Restarting() {
		fmt.Println("NexusQL updated; restarting")
		if err := restart(exe); err != nil {
			log.Fatalf("restart: %v; start nexusql again", err)
		}
		return
	}
	fmt.Println("NexusQL stopped")
}

// stateDir holds saved projects, the sample and the local access token; "" without a home folder.
func stateDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".nexusql")
}

// updatesFile keeps the daily check's answer and its switch; "" without a home folder.
func updatesFile() string {
	if dir := stateDir(); dir != "" {
		return filepath.Join(dir, "updates.json")
	}
	return ""
}

// sampleDir sits beside the saved projects; without a home folder there is no sample.
func sampleDir() string {
	if dir := stateDir(); dir != "" {
		return filepath.Join(dir, "sample")
	}
	return ""
}
