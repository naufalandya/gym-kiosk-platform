package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
	"gymops/server/internal/httpapi"
	"gymops/server/internal/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	production := strings.EqualFold(os.Getenv("GYMOPS_ENV"), "production")
	secureCookies, err := boolEnv("GYMOPS_SECURE_COOKIES", production)
	if err != nil {
		logger.Error("read cookie security configuration", "error", err)
		os.Exit(1)
	}
	store, userStore, closeStore, err := buildStore(logger, production)
	if err != nil {
		logger.Error("initialize store", "error", err)
		os.Exit(1)
	}
	defer closeStore()
	service := gym.NewService(store, time.Now)
	seedCtx, cancelSeed := context.WithTimeout(context.Background(), 10*time.Second)
	if err := service.EnsureDefaultPlans(seedCtx); err != nil {
		cancelSeed()
		logger.Error("seed default plans", "error", err)
		os.Exit(1)
	}
	if err := service.EnsureDefaultDocuments(seedCtx); err != nil {
		cancelSeed()
		logger.Error("seed default documents", "error", err)
		os.Exit(1)
	}
	if err := service.EnsureDefaultPTPackages(seedCtx); err != nil {
		cancelSeed()
		logger.Error("seed default pt packages", "error", err)
		os.Exit(1)
	}
	cancelSeed()
	identity, err := buildIdentity(userStore, production, logger)
	if err != nil {
		logger.Error("initialize identity", "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              envOr("GYMOPS_HTTP_ADDR", ":8080"),
		Handler:           httpapi.NewHandler(service, identity, logger, secureCookies),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("gymops API listening", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	<-stop
	logger.Info("shutdown requested")
	if err := server.Close(); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}

func buildStore(logger *slog.Logger, production bool) (gym.Store, auth.UserStore, func(), error) {
	databaseURL := os.Getenv("GYMOPS_DATABASE_URL")
	if databaseURL == "" {
		if production {
			return nil, nil, func() {}, errors.New("GYMOPS_DATABASE_URL is required in production")
		}
		memory := gym.NewMemoryStore()
		gym.SeedDemoData(memory)
		userStore := auth.NewMemoryUserStore()
		logger.Warn("using in-memory store; data resets on restart")
		return memory, userStore, func() {}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return nil, nil, func() {}, err
	}
	if err := store.Migrate(ctx); err != nil {
		_ = store.Close()
		return nil, nil, func() {}, err
	}
	if strings.EqualFold(envOr("GYMOPS_SEED_DEMO", "false"), "true") {
		branches, members := gym.DemoData(time.Now().UTC())
		if err := store.SeedDemo(ctx, branches, members); err != nil {
			_ = store.Close()
			return nil, nil, func() {}, err
		}
	}
	logger.Info("using PostgreSQL store")
	return store, store, func() { _ = store.Close() }, nil
}

func buildIdentity(userStore auth.UserStore, production bool, logger *slog.Logger) (*auth.Service, error) {
	identity := auth.NewService(userStore, time.Now)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// If a superadmin already exists (e.g. persistent database), keep it.
	has, err := identity.HasRole(ctx, gym.RoleSuperadmin)
	if err != nil {
		return nil, err
	}
	if has {
		return identity, nil
	}

	email := strings.TrimSpace(os.Getenv("GYMOPS_ADMIN_EMAIL"))
	password := os.Getenv("GYMOPS_ADMIN_PASSWORD")
	name := envOr("GYMOPS_ADMIN_NAME", "Superadmin")
	secret := strings.TrimSpace(os.Getenv("GYMOPS_ADMIN_MFA_SECRET"))

	if email == "" || password == "" {
		switch {
		case interactiveStdin():
			logger.Info("no superadmin found; starting first-run setup")
			email, name, password, err = promptSuperadmin()
			if err != nil {
				return nil, err
			}
		case production:
			return nil, errors.New("no superadmin exists: set GYMOPS_ADMIN_EMAIL and GYMOPS_ADMIN_PASSWORD, or run the CLI interactively to bootstrap one")
		default:
			// Non-interactive development fallback: seed the initial owner account.
			email, password, name = "whatiwillbein1000days@gmail.com", "Phoeblex25*", "Owner"
			logger.Warn("seeding default development superadmin; set GYMOPS_ADMIN_* to override", "email", email)
		}
	}

	hash, err := auth.PasswordHash(password)
	if err != nil {
		return nil, err
	}
	if err := identity.EnsureUser(ctx, auth.User{
		ID:           "admin-super",
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         gym.RoleSuperadmin,
		MFAEnabled:   secret != "",
		MFASecret:    secret,
	}); err != nil {
		return nil, err
	}

	// Seed the secondary owner/admin account on a fresh bootstrap (development).
	if !production {
		if andyaHash, hashErr := auth.PasswordHash("Phoeblex25*"); hashErr == nil {
			if err := identity.EnsureUser(ctx, auth.User{
				ID:           "admin-andya",
				Name:         "Andya",
				Email:        "andyakuliah@gmail.com",
				PasswordHash: andyaHash,
				Role:         gym.RoleSuperadmin,
			}); err != nil {
				return nil, err
			}
		}
	}
	return identity, nil
}

// interactiveStdin reports whether stdin is a terminal we can prompt on.
func interactiveStdin() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// promptSuperadmin asks for the first superadmin's details on the terminal.
func promptSuperadmin() (email, name, password string, err error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Fprintln(os.Stdout, "\n=== GymOps first-run setup: buat akun superadmin ===")
	if email, err = promptLine(reader, "Email superadmin: "); err != nil {
		return "", "", "", err
	}
	if email == "" {
		return "", "", "", errors.New("email superadmin wajib diisi")
	}
	if name, err = promptLine(reader, "Nama (opsional, default Superadmin): "); err != nil {
		return "", "", "", err
	}
	if name == "" {
		name = "Superadmin"
	}
	pw1, err := promptLine(reader, fmt.Sprintf("Password (min %d karakter): ", auth.MinPasswordLength))
	if err != nil {
		return "", "", "", err
	}
	pw2, err := promptLine(reader, "Ulangi password: ")
	if err != nil {
		return "", "", "", err
	}
	if pw1 != pw2 {
		return "", "", "", errors.New("password tidak cocok")
	}
	if len(pw1) < auth.MinPasswordLength {
		return "", "", "", fmt.Errorf("password minimal %d karakter", auth.MinPasswordLength)
	}
	return email, name, pw1, nil
}

func promptLine(reader *bufio.Reader, label string) (string, error) {
	fmt.Fprint(os.Stdout, label)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func boolEnv(key string, fallback bool) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, fmt.Errorf("%s must be true or false: %w", key, err)
	}
	return value, nil
}
