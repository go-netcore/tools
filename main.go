package main

import (
	"os"
	"strings"
)
import (
	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/gnc/internal"
)

func main() {
	collection := core.New[*ginject.ServiceCollection]()
	ginject.AddSingleton[*clix.OptionsCollection, *clix.OptionsCollection](collection)
	ginject.AddSingleton[*internal.InitOptionsHandler, *internal.InitOptionsHandler](collection)
	ginject.AddSingleton[*internal.InitHandler, *internal.InitHandler](collection)
	ginject.AddSingleton[clix.ICommandProgressHandler, *internal.ProgressHandler](collection)
	ginject.AddSingleton[clix.ICommandInvokerBuilder, *internal.InitInvokerBuilder](collection)
	ginject.AddTransientByFactory(func(s core.IServiceProvider) clix.ICommandBuilder {
		return core.New[*clix.CommandBuilder](ginject.GetServices[clix.ICommandInvokerBuilder](s))
	}, collection)
	ginject.AddSingleton[clix.ICommandService, *clix.CommandService](collection)
	services := collection.BuildServiceProvider(nil)
	ginject.GetRequiredService[clix.ICommandService](services).Invoke(strings.Join(os.Args[1:], " "), nil)
}
