package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Command(bin string, cmdOps ...string) {
	if *dryRun {
		fmt.Println(bin, cmdOps)
		return
	}
	cmd := exec.Command(bin, cmdOps...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic(err)
	}
}

var dryRun = flag.Bool("dry_run", false, "If true, it simply prints out the commands it would normally do.")

var moduleFilePath = flag.String("module_file_path", "", "Module path location.")

var GITHUB_OWNER = "github.com/pablothedeveloper"

func main() {
	executePath, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	}
	if *moduleFilePath != "" {
		executePath = *moduleFilePath
	} else {
		fmt.Println("Switching to dir:", executePath)
		if err := os.Chdir(executePath); err != nil {
			panic(err)
		}
	}
	fmt.Println("Publishing module at:", executePath)
	Command("go", "mod", "tidy")
	Command("go", "test", "./...")
	moduleName := filepath.Base(executePath)
	fmt.Println("These are the current tags:")
	Command("git", "tag", "-n") // prints all of the commit message lines.
	fmt.Println("---------------------------------")
	fmt.Println("...Also some tagging background:")
	fmt.Println("* Versioning uses the vX.Y.Z format.")
	fmt.Println("* X, Y, and Z represent major, minor, and patching changes.")
	fmt.Println("* Keep X == 0 to signal a 'no promises' api stability version.")
	fmt.Println("* X++ must reset Y and Z to 0.")
	fmt.Println("* Y++ must reset Z to 0.")
	fmt.Println("* X++ are breaking non-backward-compatible changes.")
	fmt.Println("* X++ are backward-compatible changes.")
	fmt.Println("---------------------------------")
	fmt.Println("...Now info on pre-release versions:")
	fmt.Println("* Pre-releases look like 'X.Y.Z-identifier'.")
	fmt.Println("* Identifiers are alpha.N, beta.N, and rc.N where N >1")
	fmt.Println("* Start with Alpha and increment per bug fix or minor feature.")
	fmt.Println("* When ready, promote to Beta with some stable features.")
	fmt.Println("* When ready, promote to Release Candidate with each count being a possible release.")
	fmt.Println("---------------------------------")
	fmt.Println("Enter module number such as v0.1.0:")
	reader := bufio.NewReader(os.Stdin)
	moduleVersion, err := reader.ReadString('\n') // includes new line
	if err != nil {
		fmt.Println("Error!", err)
		return
	}
	moduleVersion = strings.TrimSpace(moduleVersion)
	fmt.Println("moduleVersion entered:", moduleVersion)
	commitMsg := fmt.Sprintf("%s:changes for %v", moduleName, moduleVersion)
	// TODO: Make it select which files to add
	// TODO: Make it confirm before doing this -
	// or setup a test env to allow multiple run
	Command("git", "add", "*")
	Command("git", "commit", "-m", commitMsg)
	Command("git", "tag", moduleVersion)
	Command("git", "push", "origin", moduleVersion)
	Command("go", "list", "-m", fmt.Sprintf("%s/%s@%s", GITHUB_OWNER, moduleName, moduleVersion))
}
