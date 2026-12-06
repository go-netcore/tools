package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/tools/internal"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) (err error) {
	collection := core.New[*ginject.ServiceCollection]()
	ginject.AddSingleton[*clix.OptionsCollection, *clix.OptionsCollection](collection)
	ginject.AddSingleton[*internal.InitOptionsHandler, *internal.InitOptionsHandler](collection)
	ginject.AddSingleton[*internal.InitHandler, *internal.InitHandler](collection)
	ginject.AddSingleton[clix.ICommandProgressHandler, *internal.ProgressHandler](collection)
	ginject.AddSingleton[clix.ICommandInvokerBuilder, *internal.InitInvokerBuilder](collection)
	ginject.AddTransientByFactory(func(s core.IServiceProvider) clix.ICommandBuilder {
		return core.New[*clix.CommandBuilder](ginject.GetServices[clix.ICommandInvokerBuilder](s))
	}, collection)
	ginject.AddSingleton[clix.ICommandServiceWithError, *clix.CommandService](collection)
	services := collection.BuildServiceProvider(nil)
	if closer, ok := services.(interface{ Close() error }); ok {
		defer func() {
			err = errors.Join(err, closer.Close())
		}()
	}
	return ginject.GetRequiredService[clix.ICommandServiceWithError](services).InvokeArgs(args, nil)
}
