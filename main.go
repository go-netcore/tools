package main

import (
	"os"
	"strings"
)
import (
	"github.com/go-netcore/cli"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/gnc/internal"
)

func main() {
	collection := core.New[*ginject.ServiceCollection]()
	ginject.AddSingleton[*cli.OptionsCollection, *cli.OptionsCollection](collection)
	ginject.AddSingleton[*internal.InitOptionsHandler, *internal.InitOptionsHandler](collection)
	ginject.AddSingleton[*internal.InitHandler, *internal.InitHandler](collection)
	ginject.AddSingleton[cli.ICommandProgressHandler, *internal.ProgressHandler](collection)
	ginject.AddSingleton[cli.ICommandInvokerBuilder, *internal.InitInvokerBuilder](collection)
	ginject.AddTransientByFactory(func(s core.IServiceProvider) cli.ICommandBuilder {
		return core.New[*cli.CommandBuilder](ginject.GetServices[cli.ICommandInvokerBuilder](s))
	}, collection)
	ginject.AddSingleton[cli.ICommandService, *cli.CommandService](collection)
	services := collection.BuildServiceProvider(nil)
	ginject.GetRequiredService[cli.ICommandService](services).Invoke(strings.Join(os.Args[1:], " "), nil)
}
