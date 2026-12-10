package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/forms"
)

var cmdUser = &cobra.Command{
	Use:   "user",
	Short: "Manage users",
}

var userAdd struct {
	name, email string
	admin       bool
}

// cmdUserAdd adds a user from the command line: how the first admin gets in,
// before anyone can use Users -> Add User. The password is asked for, never
// a flag, so it stays out of the shell history.
var cmdUserAdd = &cobra.Command{
	Use:   "add",
	Short: "Add a user (--admin for a System Admin)",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, email := strings.TrimSpace(userAdd.name), strings.TrimSpace(userAdd.email)
		if name == "" || email == "" {
			return errors.New("--name and --email are required")
		}
		password, err := readPassword()
		if err != nil {
			return err
		}
		var check forms.Base
		forms.CheckPassword(&check, "password", password)
		if check.HasErrors() {
			return fmt.Errorf("password: %s", check.Errors["password"])
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		var perms int64
		if userAdd.admin {
			perms = int64(auth.PermSystemAdmin)
		}

		ctx := cmd.Context()
		conn, err := db.GetConn(ctx)
		if err != nil {
			return fmt.Errorf("connect to postgres: %w", err)
		}
		defer conn.Close(ctx)
		user, err := dbx.New(conn).CreateUser(ctx, dbx.CreateUserParams{Name: name, Email: email, PasswordHash: hash, Permissions: perms})
		if db.Violates(err, "auth_user_email_key") {
			return fmt.Errorf("another user has the email %s", email)
		}
		if err != nil {
			return fmt.Errorf("add user: %w", err)
		}
		fmt.Printf("Added %s <%s>, id %d\n", user.Name, user.Email, user.ID)
		return nil
	},
}

// readPassword asks for the password twice at a terminal, without echoing
// it; piped in, it's the first line.
func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	ask := func(prompt string) (string, error) {
		fmt.Print(prompt)
		b, err := term.ReadPassword(fd)
		fmt.Println()
		return string(b), err
	}
	p1, err := ask("Password (at least 12 characters): ")
	if err != nil {
		return "", err
	}
	p2, err := ask("Again: ")
	if err != nil {
		return "", err
	}
	if p1 != p2 {
		return "", errors.New("the passwords don't match")
	}
	return p1, nil
}

func init() {
	cmdUserAdd.Flags().StringVar(&userAdd.name, "name", "", "the user's name")
	cmdUserAdd.Flags().StringVar(&userAdd.email, "email", "", "the email they sign in with")
	cmdUserAdd.Flags().BoolVar(&userAdd.admin, "admin", false, "make them a System Admin")
	cmdUser.AddCommand(cmdUserAdd)
}
