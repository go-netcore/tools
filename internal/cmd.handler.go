package internal

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	_projectDir string
	_targetDir  string
	_signingKey string
	_initError  error
	_mains      []string
	_views      []string
}

func (t *InitHandler) Ctor() {
	t._invokers = make(map[string]func(ctx context) error)
	t._basePath, t._initError = os.Getwd()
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
	data, err := t.InvokeWithError(ctx)
	if err != nil {
		fmt.Printf("create project error: %s\r\n", err.Error())
	}
	return data
}

func (t *InitHandler) InvokeWithError(ctx context) ([]any, error) {
	if t._initError != nil {
		return nil, fmt.Errorf("resolve working directory: %w", t._initError)
	}
	defer t.cleanup()

	for _, name := range t._mains {
		if err := t._invokers[name](ctx); err != nil {
			return nil, t.fail(fmt.Errorf("create %s: %w", name, err))
		}
		t.addProgress(1)
	}
	if ctx.view {
		for _, name := range t._views {
			if err := t._invokers[name](ctx); err != nil {
				return nil, t.fail(fmt.Errorf("create %s: %w", name, err))
			}
			t.addProgress(1)
		}
	}
	if err := t.commit(); err != nil {
		return nil, t.fail(err)
	}
	t.finishProgress()
	fmt.Printf("Project %s initialization completed!\r\n", ctx.name)
	fmt.Println("Use 'go get' command in the project directory to pull dependent packages.")
	fmt.Println("Enjoy~")
	return nil, nil
}

func (t *InitHandler) Progress(c context, action func([]clix.ICommandProgressHandler)) {
	total := len(t._mains)
	if c.view {
		total += len(t._views)
	}
	t._progress = core.New[*ProgressHandler]()
	t._progress.Init(fmt.Sprintf("Preparing to initialize project [%s]...", c.name), "Waiting for initialization", total)
	action([]clix.ICommandProgressHandler{t._progress})
}

func (t *InitHandler) Usage() string {
	return "nctool init [options] [argument]"
}

func (t *InitHandler) project(ctx context) error {
	if t._basePath == "" {
		return errors.New("working directory is not available")
	}
	target, err := ensureProjectTarget(t._basePath, ctx.name)
	if err != nil {
		return err
	}
	projectDir, err := os.MkdirTemp(t._basePath, ".nctool-"+ctx.name+"-")
	if err != nil {
		return fmt.Errorf("create staging directory: %w", err)
	}
	if err := os.Chmod(projectDir, 0755); err != nil {
		_ = os.RemoveAll(projectDir)
		return fmt.Errorf("set staging directory permissions: %w", err)
	}
	signingKey, err := newSigningKey()
	if err != nil {
		_ = os.RemoveAll(projectDir)
		return err
	}
	t._projectDir = projectDir
	t._targetDir = target
	t._signingKey = signingKey
	return nil
}

func (t *InitHandler) dir4internal(context) error   { return t.mkdir("internal") }
func (t *InitHandler) dir4controller(context) error { return t.mkdir("controller") }
func (t *InitHandler) dir4models(context) error     { return t.mkdir("models") }

func (t *InitHandler) name(ctx context) error {
	return t.writeTemplate("template/main.template", "main.go", ctx.name)
}

func (t *InitHandler) mod(ctx context) error {
	return t.writeTemplate("template/mod.template", "go.mod", ctx.name)
}

func (t *InitHandler) production(context) error {
	return t.writeTemplate("template/app.template", "app.json")
}

func (t *InitHandler) development(context) error {
	return t.writeTemplate("template/app.dev.template", "app.dev.json")
}

func (t *InitHandler) startup(ctx context) error {
	source := "template/startup.api.template"
	if ctx.view {
		source = "template/startup.view.template"
	}
	return t.writeTemplate(source, "internal/startup.go", ctx.name, t._signingKey)
}

func (t *InitHandler) controller(ctx context) error {
	return t.writeTemplate("template/controller.api.template", "controller/user.go", ctx.name)
}

func (t *InitHandler) model4user(context) error {
	return t.writeTemplate("template/model.user.template", "models/user.go")
}

func (t *InitHandler) model4response(context) error {
	return t.writeTemplate("template/model.response.template", "models/response.go")
}

func (t *InitHandler) dir4www(context) error   { return t.mkdir("wwwroot") }
func (t *InitHandler) dir4css(context) error   { return t.mkdir("wwwroot/css") }
func (t *InitHandler) dir4image(context) error { return t.mkdir("wwwroot/image") }
func (t *InitHandler) dir4js(context) error    { return t.mkdir("wwwroot/js") }
func (t *InitHandler) dir4view(context) error  { return t.mkdir("views") }
func (t *InitHandler) dir4home(context) error  { return t.mkdir("views/home") }

func (t *InitHandler) home(context) error {
	return t.writeTemplate("template/controller.view.template", "controller/home.go")
}

func (t *InitHandler) index(context) error {
	return t.writeTemplate("template/index.template", "views/home/index.html")
}

func (t *InitHandler) js(context) error {
	return t.writeTemplate("template/site.js", "wwwroot/js/site.js")
}

func (t *InitHandler) css(context) error {
	return t.writeTemplate("template/site.css", "wwwroot/css/site.css")
}

func (t *InitHandler) favicon16(context) error {
	return t.writeTemplate("template/favicon-16x16.png", "wwwroot/image/favicon-16x16.png")
}

func (t *InitHandler) favicon32(context) error {
	return t.writeTemplate("template/favicon-32x32.png", "wwwroot/image/favicon-32x32.png")
}

func (t *InitHandler) mkdir(relative string) error {
	if t._projectDir == "" {
		return errors.New("project staging directory is not initialized")
	}
	target, err := safeJoin(t._projectDir, relative)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return fmt.Errorf("create directory %q: %w", relative, err)
	}
	return nil
}

func (t *InitHandler) writeTemplate(source, destination string, format ...any) error {
	content, err := templates.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read embedded template %q: %w", source, err)
	}
	if len(format) > 0 {
		content = []byte(fmt.Sprintf(string(content), format...))
	}
	if err := t.writeFile(destination, content); err != nil {
		return fmt.Errorf("write %q: %w", destination, err)
	}
	return nil
}

func (t *InitHandler) writeFile(destination string, content []byte) error {
	if t._projectDir == "" {
		return errors.New("project staging directory is not initialized")
	}
	target, err := safeJoin(t._projectDir, destination)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		closeErr := file.Close()
		return errors.Join(err, closeErr)
	}
	if err := file.Sync(); err != nil {
		closeErr := file.Close()
		return errors.Join(err, closeErr)
	}
	if err := file.Close(); err != nil {
		return err
	}
	return nil
}

func (t *InitHandler) commit() error {
	if t._projectDir == "" || t._targetDir == "" {
		return errors.New("project staging directory is not initialized")
	}
	if _, err := os.Lstat(t._targetDir); err == nil {
		return fmt.Errorf("the project [%s] already exists", filepath.Base(t._targetDir))
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect project target: %w", err)
	}
	if err := os.Rename(t._projectDir, t._targetDir); err != nil {
		return fmt.Errorf("publish project directory: %w", err)
	}
	t._projectDir = ""
	return nil
}

func (t *InitHandler) cleanup() {
	if t._projectDir == "" {
		return
	}
	if err := os.RemoveAll(t._projectDir); err != nil {
		fmt.Printf("cleanup staging directory failed: %s\r\n", err.Error())
	}
	t._projectDir = ""
}

func (t *InitHandler) addProgress(value int) {
	if t._progress != nil {
		t._progress.Add(value)
	}
}

func (t *InitHandler) finishProgress() {
	if t._progress != nil {
		t._progress.Finish()
	}
}

func (t *InitHandler) fail(err error) error {
	if t._progress != nil {
		t._progress.Fail(err)
	}
	return err
}

func newSigningKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("generate JWT signing key: %w", err)
	}
	return hex.EncodeToString(key), nil
}
