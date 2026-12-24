package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wails "github.com/wailsapp/wails/v2/pkg/runtime"
	"termik/internal/updater"
)

func (a *App) CheckUpdates() (*updater.Release, error) {
	return a.checkUpdates(context.Background())
}

func (a *App) checkUpdates(parent context.Context) (*updater.Release, error) {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	r, err := updater.Check(ctx, AppVersion)
	if err != nil {
		return nil, fmt.Errorf("не удалось проверить обновления: %w", err)
	}
	a.updateMu.Lock()
	a.updatePending = r
	a.updateMu.Unlock()
	return r, nil
}

func (a *App) OpenUpdatesPage() {
	if a.ctx != nil {
		wails.BrowserOpenURL(a.ctx, "https://github.com/psysht/Termik/releases")
	}
}

func (a *App) InstallUpdate() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("автоматическое обновление доступно только в Windows")
	}
	a.updateMu.Lock()
	if a.updateCancel != nil {
		a.updateMu.Unlock()
		return fmt.Errorf("обновление уже загружается")
	}
	r := a.updatePending
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	a.updateCancel = cancel
	a.updateMu.Unlock()
	defer func() { cancel(); a.updateMu.Lock(); a.updateCancel = nil; a.updateMu.Unlock() }()
	if r == nil || !r.Newer {
		return fmt.Errorf("сначала проверьте наличие обновлений")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Base(exe), "termik.exe") {
		return fmt.Errorf("обновление недоступно для режима разработки")
	}
	// An AppData fallback alone does not mean the executable was installed by Inno Setup.
	scope := ""
	if !a.paths.IsPortable {
		if _, e := os.Stat(filepath.Join(filepath.Dir(exe), "unins000.exe")); e != nil {
			return fmt.Errorf("установленная версия не обнаружена; скачайте обновление вручную")
		}
		scope, err = installedScope(filepath.Dir(exe))
		if err != nil {
			return err
		}
	}
	dir, file, err := updater.Download(ctx, r, a.paths.IsPortable, func(percent int) {
		if a.ctx != nil {
			wails.EventsEmit(a.ctx, "update:progress", percent)
		}
	})
	if err != nil {
		return fmt.Errorf("не удалось подготовить обновление: %w", err)
	}
	if err = ctx.Err(); err != nil {
		_ = os.RemoveAll(dir)
		return err
	}
	if err = launchUpdateAfterExit(exe, file, dir, a.paths.IsPortable, scope); err != nil {
		_ = os.RemoveAll(dir)
		return err
	}
	a.QuitApp()
	return nil
}

func (a *App) CancelUpdate() {
	a.updateMu.Lock()
	cancel := a.updateCancel
	a.updateMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) updateScheduler(ctx context.Context) {
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		settings, err := a.store.GetAppSettings()
		if err == nil && settings.AutoUpdateCheck {
			last, e := a.store.UpdateLastCheck()
			if e == nil && (last.IsZero() || last.After(time.Now()) || time.Since(last) >= 24*time.Hour) {
				_ = a.store.SetUpdateLastCheck(time.Now())
				if r, e := a.checkUpdates(ctx); e == nil && r.Newer {
					if a.sysTray != nil {
						a.sysTray.Notify("Доступно обновление Termik", "Откройте настройки обновления, чтобы узнать подробности.")
					}
					wails.EventsEmit(ctx, "update:available", r.Tag)
				}
			}
		}
		timer.Reset(time.Hour)
	}
}
