package internal

import (
	"bufio"
	"embed"
	"fmt"
	"image/png"
	"os"
	"time"
)
import (
	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
)

//go:embed "template/*"
var templates embed.FS

type InitHandler struct {
	_handler    *InitOptionsHandler
	_progress   *ProgressHandler
	_collection *clix.OptionsCollection
	_invokers   map[string]func(ctx context) error
	_basePath   string
	_mains      []string
	_views      []string
}

func (t *InitHandler) Ctor() {
	t._invokers = make(map[string]func(ctx context) error)
	p, _ := os.Getwd()
	t._basePath = p
	t._mains = []string{"p", "d_i", "d_c", "d_m", "f_main", "f_mod", "f_s", "f_a", "f_d", "f_cu", "f_mu", "f_mr"}
	t._views = []string{"d_w", "d_wc", "d_wi", "d_wj", "d_v", "d_vh", "f_ch", "f_i", "f_css", "f_js", "f_f16", "f_f32"}
}
func (t *InitHandler) CtorOptions(h *InitOptionsHandler, c *clix.OptionsCollection) {
	t.Ctor()
	t._handler = h
	t._collection = c
}
func (t *InitHandler) Configure() (clix.IOptionsHandler[context], *clix.OptionsCollection) {
	t._collection.Add("n", t._handler.name, "project name", true, true)
	t._collection.Add("view", t._handler.view, "example template for creating MVC and page-view", false, false)
	t._invokers["p"] = t.project
	t._invokers["d_i"] = t.dir4internal
	t._invokers["d_c"] = t.dir4controller
	t._invokers["d_m"] = t.dir4models
	t._invokers["f_main"] = t.name
	t._invokers["f_mod"] = t.mod
	t._invokers["f_s"] = t.startup
	t._invokers["f_a"] = t.production
	t._invokers["f_d"] = t.development
	t._invokers["f_cu"] = t.controller
	t._invokers["f_mu"] = t.model4user
	t._invokers["f_mr"] = t.model4response
	t._invokers["d_w"] = t.dir4www
	t._invokers["d_wc"] = t.dir4css
	t._invokers["d_wi"] = t.dir4image
	t._invokers["d_wj"] = t.dir4js
	t._invokers["d_v"] = t.dir4view
	t._invokers["d_vh"] = t.dir4home
	t._invokers["f_ch"] = t.home
	t._invokers["f_i"] = t.index
	t._invokers["f_css"] = t.css
	t._invokers["f_js"] = t.js
	t._invokers["f_f16"] = t.favicon16
	t._invokers["f_f32"] = t.favicon32
	return t._handler, t._collection
}

func (t *InitHandler) Invoke(ctx context) []any {
	for _, v := range t._mains {
		if err := t._invokers[v](ctx); err != nil {
			fmt.Printf("create %s file error: %s\r\n", v, err.Error())
			return nil
		}
		t._progress.Add(1)
		time.Sleep(time.Millisecond * 100)
	}
	if ctx.view {
		for _, v := range t._views {
			if err := t._invokers[v](ctx); err != nil {
				fmt.Printf("create %s file error: %s\n", v, err.Error())
				return nil
			}
			t._progress.Add(1)
			time.Sleep(time.Millisecond * 100)
		}
	}
	fmt.Printf("Project %s initialization completed!\r\n", ctx.name)
	fmt.Println("Use 'go get' command in the project directory to pull dependent packages.")
	fmt.Println("Enjoy~")
	return nil
}
func (t *InitHandler) Progress(c context, action func([]clix.ICommandProgressHandler)) {
	total := len(t._mains)
	if c.view {
		total += len(t._views)
	}
	t._progress = core.New[*ProgressHandler]()
	t._progress.head = fmt.Sprintf("Preparing to initialize project [%s]...", c.name)
	t._progress.name = fmt.Sprintf("Waiting for initialization")
	t._progress.total = total
	t._progress.enable = true
	t._progress.Start()
	action([]clix.ICommandProgressHandler{t._progress})
}
func (t *InitHandler) Usage() string {
	return "gnc init [options] [argument]"
}
func (t *InitHandler) project(ctx context) error {
	return os.Mkdir(ctx.name, os.ModePerm)
}

func (t *InitHandler) dir4internal(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"internal", os.ModePerm)
}

func (t *InitHandler) dir4controller(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"controller", os.ModePerm)
}

func (t *InitHandler) dir4models(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"models", os.ModePerm)
}

func (t *InitHandler) name(ctx context) error {
	tmp, _ := templates.ReadFile("template/main.template")
	content := fmt.Sprintf(string(tmp), ctx.name)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/main.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, content)
	} else {
		return err
	}
}

func (t *InitHandler) mod(ctx context) error {
	tmp, _ := templates.ReadFile("template/mod.template")
	content := fmt.Sprintf(string(tmp), ctx.name)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/go.mod", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, content)
	} else {
		return err
	}
}

func (t *InitHandler) production(ctx context) error {
	tmp, _ := templates.ReadFile("template/app.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/app.json", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) development(ctx context) error {
	tmp, _ := templates.ReadFile("template/app.dev.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/app.dev.json", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) startup(ctx context) error {
	var content string
	var tmp []byte
	if ctx.view {
		tmp, _ = templates.ReadFile("template/startup.view.template")
	} else {
		tmp, _ = templates.ReadFile("template/startup.api.template")
	}
	content = fmt.Sprintf(string(tmp), ctx.name)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/internal/startup.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, content)
	} else {
		return err
	}
}

func (t *InitHandler) controller(ctx context) error {
	tmp, _ := templates.ReadFile("template/controller.api.template")
	content := fmt.Sprintf(string(tmp), ctx.name)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/controller/user.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, content)
	} else {
		return err
	}
}

func (t *InitHandler) model4user(ctx context) error {
	tmp, _ := templates.ReadFile("template/model.user.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/models/user.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) model4response(ctx context) error {
	tmp, _ := templates.ReadFile("template/model.response.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/models/response.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) dir4www(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"wwwroot", os.ModePerm)
}
func (t *InitHandler) dir4css(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"wwwroot/css", os.ModePerm)
}
func (t *InitHandler) dir4image(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"wwwroot/image", os.ModePerm)
}
func (t *InitHandler) dir4js(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"wwwroot/js", os.ModePerm)
}
func (t *InitHandler) dir4view(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"views", os.ModePerm)
}
func (t *InitHandler) dir4home(ctx context) error {
	return os.Mkdir(ctx.name+"/"+"views/"+"home", os.ModePerm)
}

func (t *InitHandler) home(ctx context) error {
	tmp, _ := templates.ReadFile("template/controller.view.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/controller/home.go", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) index(ctx context) error {
	tmp, _ := templates.ReadFile("template/index.template")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/views/home/index.html", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) js(ctx context) error {
	tmp, _ := templates.ReadFile("template/site.js")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/wwwroot/js/site.js", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) css(ctx context) error {
	tmp, _ := templates.ReadFile("template/site.css")
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/wwwroot/css/site.css", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		return t.fileProvider(file, string(tmp))
	} else {
		return err
	}
}

func (t *InitHandler) favicon16(ctx context) error {
	tmp, _ := templates.Open("template/favicon-16x16.png")
	img, _ := png.Decode(tmp)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/wwwroot/image/favicon-16x16.png", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		defer file.Close()
		return png.Encode(file, img)
	} else {
		return err
	}
}
func (t *InitHandler) favicon32(ctx context) error {
	tmp, _ := templates.Open("template/favicon-32x32.png")
	img, _ := png.Decode(tmp)
	if file, err := os.OpenFile(fmt.Sprintf("%s/%s/wwwroot/image/favicon-32x32.png", t._basePath, ctx.name), os.O_RDWR|os.O_CREATE, 0755); err == nil {
		defer file.Close()
		return png.Encode(file, img)
	} else {
		return err
	}
}
func (t *InitHandler) fileProvider(file *os.File, text string) error {
	defer file.Close()
	writer := bufio.NewWriter(file)
	_, err := writer.WriteString(text)
	if err != nil {
		return err
	}
	writer.Flush()
	return err
}
