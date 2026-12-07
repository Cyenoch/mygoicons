// Command verify-consumer exercises consumer installation without workspace overrides.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	version := flag.String("version", "v0.4.0", "published tag or full commit")
	local := flag.Bool("local", false, "verify the local checkout via module replacement")
	addCollection := flag.Bool("add", false, "also verify one-command MingCute import and offline check")
	flag.Parse()
	if !*local && !regexp.MustCompile(`^(v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?|[0-9a-f]{40})$`).MatchString(*version) {
		return fmt.Errorf("use a fixed release or full commit")
	}
	repoDir, err := os.Getwd()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "mygoicons-consumer-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cache := filepath.Join(dir, "modcache")
	env := []string{}
	for _, e := range os.Environ() {
		key, _, _ := strings.Cut(e, "=")
		switch strings.ToUpper(key) {
		case "GOENV", "GOWORK", "GOFLAGS", "GOMODCACHE", "GOPROXY", "GOSUMDB", "GOPRIVATE", "GONOSUMDB", "GONOPROXY", "CGO_ENABLED":
			continue
		}
		env = append(env, e)
	}
	env = append(env, "GOENV=off", "GOWORK=off", "GOFLAGS=", "GOMODCACHE="+cache, "GOPROXY=https://proxy.golang.org,direct", "GOSUMDB=sum.golang.org", "GOPRIVATE=", "GONOSUMDB=", "GONOPROXY=", "CGO_ENABLED=0")
	commandIn := func(workDir string, args ...string) ([]byte, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = workDir
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			return out, fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, out)
		}
		return out, nil
	}
	command := func(args ...string) ([]byte, error) {
		return commandIn(dir, args...)
	}
	write := func(name, content string) error {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			return err
		}
		return os.WriteFile(p, []byte(content), 0644)
	}
	if _, err = command("mod", "init", "example.com/iconconsumer"); err != nil {
		return err
	}

	var modDir, modLabel, localIconify string
	if *local {
		modDir = repoDir
		modLabel = "local checkout"
		localIconify = filepath.Join(dir, "iconify-bin.exe")
		if _, err = commandIn(repoDir, "build", "-o", localIconify, "./cmd/iconify"); err != nil {
			return err
		}
		if _, err = command("mod", "edit",
			"-require=github.com/Cyenoch/mygoicons@v0.0.0-00010101000000-000000000000",
			"-replace=github.com/Cyenoch/mygoicons="+repoDir,
		); err != nil {
			return err
		}
	} else {
		if _, err = command("get", "github.com/Cyenoch/mygoicons@"+*version); err != nil {
			return err
		}
		raw, err := command("mod", "download", "-json", "github.com/Cyenoch/mygoicons@"+*version)
		if err != nil {
			return err
		}
		var mod struct{ Dir, Version, Zip string }
		if err = json.Unmarshal(raw, &mod); err != nil {
			return err
		}
		zip, err := os.Stat(mod.Zip)
		if err != nil {
			return err
		}
		modDir = mod.Dir
		modLabel = fmt.Sprintf("Remote %s (module zip: %d bytes)", mod.Version, zip.Size())
	}

	// Select the consumer UI template matching the MyGo version required by the target revision.
	mygoVerOut, err := commandIn(modDir, "list", "-m", "-f", "{{.Version}}", "github.com/egoist/mygo")
	if err != nil {
		return err
	}
	v1UI := isMyGoV1(string(mygoVerOut))

	if err = write("main.go", nativeMain("github.com/Cyenoch/mygoicons/lucide", "lucide", v1UI)); err != nil {
		return err
	}
	if _, err = command("mod", "tidy"); err != nil {
		return err
	}
	if _, err = command("build", "-trimpath", "-o", filepath.Join(dir, "native-app"), "."); err != nil {
		return err
	}

	runIconify := func(args ...string) error {
		if *local {
			cmd := exec.Command(localIconify, args...)
			cmd.Dir = dir
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("iconify %s: %w\n%s", strings.Join(args, " "), err, out)
			}
			return nil
		}
		runArgs := append([]string{"run", "github.com/Cyenoch/mygoicons/cmd/iconify@" + *version}, args...)
		_, err := command(runArgs...)
		return err
	}

	input := filepath.Join(modDir, "sources", "lucide", "icons.json")
	if err = runIconify("-input", input, "-out", "appicons/icons_gen.go", "-package", "appicons", "-icons", "search,arrow-right"); err != nil {
		return err
	}
	if err = runIconify("-input", input, "-out", "appicons/icons_gen.go", "-package", "appicons", "-icons", "search,arrow-right", "-check"); err != nil {
		return err
	}
	if err = write("main.go", nativeMain("example.com/iconconsumer/appicons", "appicons", v1UI)); err != nil {
		return err
	}
	dropArgs := []string{"mod", "edit", "-droprequire=github.com/Cyenoch/mygoicons"}
	if *local {
		dropArgs = append(dropArgs, "-dropreplace=github.com/Cyenoch/mygoicons")
	}
	if _, err = command(dropArgs...); err != nil {
		return err
	}
	if _, err = command("mod", "tidy"); err != nil {
		return err
	}
	mods, err := command("list", "-m", "all")
	if err != nil {
		return err
	}
	if bytes.Contains(mods, []byte("github.com/Cyenoch/mygoicons")) {
		return fmt.Errorf("subset still depends on generator module")
	}
	if _, err = command("build", "-trimpath", "-o", filepath.Join(dir, "subset-app"), "."); err != nil {
		return err
	}
	if *addCollection {
		if err = runIconify("add", "mingcute@1.2.8", "-icons", "search-line,home-1-line"); err != nil {
			return err
		}
		if err = runIconify("add", "mingcute", "-check"); err != nil {
			return err
		}
		source := strings.Replace(nativeMain("example.com/iconconsumer/internal/mingcute", "mingcute", v1UI), "mingcute.Search()", "mingcute.SearchLine()", 1)
		if err = write("main.go", source); err != nil {
			return err
		}
		if _, err = command("mod", "tidy"); err != nil {
			return err
		}
		if _, err = command("build", "-trimpath", "-o", filepath.Join(dir, "imported-app"), "."); err != nil {
			return err
		}
		mods, err = command("list", "-m", "all")
		if err != nil {
			return err
		}
		if bytes.Contains(mods, []byte("github.com/Cyenoch/mygoicons")) {
			return fmt.Errorf("imported package retains generator dependency")
		}
		fmt.Println("One-command MingCute import, saved-selection offline check and standalone native build passed.")
	}
	fmt.Printf("%s (MyGo %s): installed with an empty module cache; native app built; fixed generator and -check passed; standalone subset built without mygoicons dependency.\n", modLabel, strings.TrimSpace(string(mygoVerOut)))
	return nil
}

func isMyGoV1(version string) bool {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	return err == nil && n >= 1
}

func nativeMain(importPath, pkg string, v1UI bool) string {
	if v1UI {
		return fmt.Sprintf(`package main
import("log";"github.com/egoist/mygo";s "github.com/egoist/mygo/style";"github.com/egoist/mygo/ui";%q)
func main(){mygo.App.WhenReady(func(){w:=mygo.NewWindow(mygo.WindowOptions{Title:"Icon consumer",Width:320,Height:240,Content:ui.View(func(){ui.Icon(%s.Search()).Style(s.Width(24),s.Height(24)).Label("Search")})});w.Show()});if err:=mygo.App.Run();err!=nil{log.Fatal(err)}}
`, importPath, pkg)
	}
	return fmt.Sprintf(`package main
import("log";"github.com/egoist/mygo";"github.com/egoist/mygo/ui";%q)
func main(){mygo.App.WhenReady(func(){w:=mygo.NewWindow(mygo.WindowOptions{Title:"Icon consumer",Width:320,Height:240,Content:ui.View(func(c *ui.Context){ui.Icon(c,%s.Search()).Size(24,24).Label("Search")})});w.Show()});if err:=mygo.App.Run();err!=nil{log.Fatal(err)}}
`, importPath, pkg)
}
