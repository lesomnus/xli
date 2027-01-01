package xli_test

import (
	"context"
	"os"

	"github.com/lesomnus/xli"
	"github.com/lesomnus/xli/arg"
	"github.com/lesomnus/xli/flg"
)

// A command with many commands below it reads better with them under a few
// headings. Those given no category are listed first, and each category
// after them under its name, in help, in shell completion and in the
// generated documentation.
func ExampleCommands_WithCategory() {
	leaf := func(name string, brief string) *xli.Command {
		return &xli.Command{Name: name, Brief: brief}
	}

	cmd := &xli.Command{
		Name:  "shop",
		Brief: "run a small shop",
		Commands: xli.Commands{
			leaf("login", "sign in to the shop"),
			leaf("version", "print the version"),
		}.WithCategory("Catalog",
			leaf("product", "list and edit products"),
			leaf("price", "set the price of a product"),
		).WithCategory("Orders",
			leaf("order", "list and inspect orders"),
			leaf("refund", "pay an order back"),
		),

		Writer: os.Stdout,
	}

	cmd.Run(context.Background(), []string{"--help"})
	// Output:
	// Name:
	//     shop - run a small shop
	//
	// Usage:
	//     shop [command]
	//
	// Commands:
	//     login     sign in to the shop
	//     version   print the version
	//
	//   Catalog:
	//     product   list and edit products
	//     price     set the price of a product
	//
	//   Orders:
	//     order     list and inspect orders
	//     refund    pay an order back
	//
	// Options:
	//     -h, --help       show help
	//         --help-all   show help of every command below too
}

// Flags are put in categories the same way, and a command says which it is
// in itself with its Category field.
func ExampleCommand_PrintHelp() {
	port := 8080
	cmd := &xli.Command{
		Name:  "serve",
		Brief: "serve the shop",
		Synop: `
			Serves the shop over HTTP until it is interrupted.
			Orders that are being paid are finished first.
		`,
		Flags: flg.Flags{
			&flg.Int{Name: "port", Alias: 'p', Brief: "port to listen on", Default: &port},
			&flg.Switch{Name: "verbose", Alias: 'v', Brief: "say what is being done"},
		}.WithCategory("Storage",
			&flg.String{Name: "database", Brief: "where the orders are kept", Required: true},
			&flg.Duration{Name: "backup-every", Brief: "how often they are copied"},
		),
		Args: arg.Args{
			&arg.String{Name: "ADDR", Brief: "address to listen on", Optional: true},
		},
		Examples: `
			# Serve on every address, keeping the orders in a file.
			serve --database=orders.db 0.0.0.0
		`,
	}

	cmd.PrintHelp(os.Stdout)
	// Output:
	// Name:
	//     serve - serve the shop
	//
	// Usage:
	//     serve [options] [ADDR]
	//
	// Description:
	//     Serves the shop over HTTP until it is interrupted.
	//     Orders that are being paid are finished first.
	//
	// Arguments:
	//     ADDR   address to listen on
	//
	// Options:
	//     -h, --help                    show help
	//     -p, --port int                port to listen on (default: 8080)
	//     -v, --verbose                 say what is being done
	//
	//   Storage:
	//         --database string         where the orders are kept (required)
	//         --backup-every duration   how often they are copied
	//
	// Examples:
	//     # Serve on every address, keeping the orders in a file.
	//     serve --database=orders.db 0.0.0.0
}
