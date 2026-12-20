package cli

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/d0whc3r/agent-warmup/internal/domain"
	"github.com/d0whc3r/agent-warmup/internal/logs"
	"github.com/d0whc3r/agent-warmup/internal/scheduler"
	"github.com/d0whc3r/agent-warmup/internal/warmup"
)

//go:embed all:panel
var panel embed.FS

func (a *app) webCmd() *cobra.Command {
	return &cobra.Command{
		Use: "web", Short: "Serve the local control panel and print its private URL", Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			listener, err := new(net.ListenConfig).Listen(ctx, "tcp4", "127.0.0.1:0")
			if err != nil {
				return fmt.Errorf("listen locally: %w", err)
			}
			host, token := listener.Addr().String(), rand.Text()
			server := &http.Server{
				Handler: a.webHandler(host, token), ReadTimeout: 10 * time.Second, IdleTimeout: time.Minute,
				BaseContext: func(net.Listener) context.Context { return ctx },
			}
			stop := context.AfterFunc(ctx, func() {
				if err := server.Close(); err != nil {
					slog.Error("close panel", "error", err)
				}
			})
			defer stop()
			fmt.Fprintf(a.out, "Open this private link in your browser (Ctrl+C to stop):\nhttp://%s/#access=%s\n", host, token)
			if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("serve panel: %w", err)
			}
			return nil
		},
	}
}

func (a *app) webHandler(host, token string) http.Handler {
	assets, err := fs.Sub(panel, "panel")
	if err != nil {
		panic(err)
	}
	files := http.FileServerFS(assets)
	var writing sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "Invalid host", http.StatusForbidden)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			files.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+token || (r.Method != http.MethodGet && r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Open the current private link from the terminal.", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/status" {
			a.webStatus(w, r)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Expected POST", http.StatusMethodNotAllowed)
			return
		}
		if !writing.TryLock() {
			http.Error(w, "Another action is running.", http.StatusConflict)
			return
		}
		defer writing.Unlock()
		var output strings.Builder
		local := *a
		local.out, local.errOut = &output, &output
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := local.webAction(r, strings.TrimPrefix(r.URL.Path, "/api/")); err != nil {
			http.Error(w, output.String()+err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, output.String())
	})
}

func (a *app) webStatus(w http.ResponseWriter, r *http.Request) {
	cfg, err := a.load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	st, err := warmup.ReadStatus(r.Context(), a.paths, cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lines, err := logs.Tail(a.paths, 200)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	now := time.Now()
	var next string
	if st.Scheduler.Active {
		if ticks := scheduler.Ticks(cfg, now, now.AddDate(0, 0, 2)); len(ticks) > 0 {
			next = ticks[0].Format("Mon 15:04")
		}
	}
	if err := json.NewEncoder(w).Encode(struct {
		warmup.Status
		IDs   []domain.ProviderID
		Lines []string
		Now   time.Time
		Next  string
	}{st, domain.ProviderIDs, lines, now, next}); err != nil {
		slog.Error("send panel status", "error", err)
	}
}

func (a *app) webAction(r *http.Request, action string) error {
	ctx := r.Context()
	switch action {
	case "run":
		return a.runConfirmed(ctx, r.Body)
	case "start", "stop", "restart", "usage":
		root := a.rootCmd() //nolint:contextcheck // ExecuteContext supplies the request context.
		root.PersistentPreRun = nil
		root.SetArgs([]string{action})
		root.SetOut(a.out)
		root.SetErr(a.errOut)
		return root.ExecuteContext(ctx)
	case "save", "detect":
		id, err := domain.ParseProviderID(r.URL.Query().Get("id"))
		if err != nil {
			return err
		}
		cfg, err := a.load()
		if err != nil {
			return err
		}
		if action == "detect" {
			path, err := a.tuiActions().Detect(ctx, cfg, id)
			if err != nil {
				return err
			}
			fmt.Fprint(a.out, path)
			return nil
		}
		var edit struct{ Before, After *domain.ProviderConfig }
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&edit); err != nil {
			return fmt.Errorf("read settings: %w", err)
		}
		if dec.Decode(new(any)) != io.EOF || edit.After == nil || edit.Before == nil {
			return errors.New("expected original and updated settings")
		}
		if *edit.Before != cfg.Providers[id] {
			return errors.New("settings changed on disk. Reopen this provider before saving")
		}
		cfg.Providers[id] = *edit.After
		return a.commit(ctx, cfg, string(id)+" saved")
	default:
		return errors.New("unknown panel action")
	}
}

func (a *app) runConfirmed(ctx context.Context, body io.Reader) error {
	var confirmed domain.Config
	if err := json.NewDecoder(body).Decode(&confirmed); err != nil {
		return fmt.Errorf("read run confirmation: %w", err)
	}
	cfg, err := a.load()
	if err != nil {
		return err
	}
	if !maps.Equal(confirmed.Providers, cfg.Providers) || len(cfg.Enabled()) == 0 {
		return errors.New("review the enabled providers and confirm again")
	}
	results, err := a.tuiRunNow(ctx, cfg)
	if err != nil {
		return err
	}
	return a.reportArms(results, linesAll)
}
