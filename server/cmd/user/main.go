// Command user manages Calo Hub accounts. There is no self-service signup:
// operators create accounts and set passwords here.
//
//	user create  -username alice -name "Alice Nguyen"
//	user passwd  -username alice
//	user disable -username alice
//	user enable  -username alice
//	user list
//
// It connects to DATABASE_URL only; it never falls back to SUPABASE_DATABASE_URL,
// so pointing it at production has to be explicit. Passwords are read from the
// terminal without echo, or from stdin (one line) when stdin is not a terminal.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/solenfw/calo-hub/internal/auth"
	"github.com/solenfw/calo-hub/internal/db"
	"github.com/solenfw/calo-hub/internal/repository"
)

const usage = `usage: user <command> [flags]

commands:
  create  -username NAME [-name "Display Name"]   create an account (prompts for password)
  passwd  -username NAME                          set a new password and sign out its sessions
  disable -username NAME                          block login and sign out its sessions
  enable  -username NAME                          allow login again
  list                                            list accounts
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("missing command")
	}
	command, args := args[0], args[1:]

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	username := flags.String("username", "", "account username")
	displayName := flags.String("name", "", "display name shown in the app")
	if err := flags.Parse(args); err != nil {
		return err
	}
	*username = strings.TrimSpace(*username)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	users := repository.NewUserRepository(pool)

	switch command {
	case "create":
		if err := validateUsername(*username); err != nil {
			return err
		}
		hash, err := readNewPasswordHash()
		if err != nil {
			return err
		}
		user, err := users.CreateUser(ctx, *username, strings.TrimSpace(*displayName), hash)
		if errors.Is(err, repository.ErrConflict) {
			return fmt.Errorf("username %q is already taken", *username)
		}
		if err != nil {
			return err
		}
		fmt.Printf("created user %q (id %d)\n", user.Username, user.ID)

	case "passwd":
		if *username == "" {
			return errors.New("-username is required")
		}
		hash, err := readNewPasswordHash()
		if err != nil {
			return err
		}
		if err := users.SetPassword(ctx, *username, hash); err != nil {
			return notFoundAsMessage(err, *username)
		}
		fmt.Printf("password updated for %q; existing sessions were signed out\n", *username)

	case "disable", "enable":
		if *username == "" {
			return errors.New("-username is required")
		}
		active := command == "enable"
		if err := users.SetActive(ctx, *username, active); err != nil {
			return notFoundAsMessage(err, *username)
		}
		fmt.Printf("user %q %sd\n", *username, command)

	case "list":
		all, err := users.ListUsers(ctx)
		if err != nil {
			return err
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tUSERNAME\tNAME\tACTIVE\tLAST LOGIN")
		for _, u := range all {
			lastLogin := "never"
			if u.LastLoginAt != nil {
				lastLogin = u.LastLoginAt.Local().Format("2006-01-02 15:04")
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%t\t%s\n", u.ID, u.Username, u.DisplayName, u.IsActive, lastLogin)
		}
		return w.Flush()

	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", command)
	}
	return nil
}

func validateUsername(username string) error {
	if username == "" {
		return errors.New("-username is required")
	}
	if len(username) > 64 || strings.ContainsFunc(username, func(r rune) bool { return r <= ' ' }) {
		return errors.New("username must be at most 64 characters with no spaces")
	}
	return nil
}

func notFoundAsMessage(err error, username string) error {
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("no user named %q", username)
	}
	return err
}

// readNewPasswordHash prompts twice on a terminal, or reads one line from a
// pipe, and returns the bcrypt hash.
func readNewPasswordHash() (string, error) {
	var password string
	if term.IsTerminal(int(os.Stdin.Fd())) {
		first, err := prompt("New password: ")
		if err != nil {
			return "", err
		}
		second, err := prompt("Repeat password: ")
		if err != nil {
			return "", err
		}
		if first != second {
			return "", errors.New("passwords do not match")
		}
		password = first
	} else {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		password = strings.TrimRight(line, "\r\n")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func prompt(label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(raw), err
}
