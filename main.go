// agentpin - lock and verify the agent config files a repository carries.
package main

import (
	"flag"
	"fmt"
	"os"
)

const version = "1.0.0"

func usage() {
	fmt.Fprint(os.Stderr, `agentpin `+version+` - lock and verify agent config files

usage:
  agentpin init [--root DIR]
  agentpin verify [--strict-pins] [--root DIR]
  agentpin diff [--root DIR]
  agentpin update FILE [--root DIR]
  agentpin hook install [--force] [--root DIR]
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	command, args := os.Args[1], os.Args[2:]
	switch command {
	case "init":
		os.Exit(runInit(args))
	case "verify":
		os.Exit(runVerify(args))
	case "diff":
		os.Exit(runDiff(args))
	case "update":
		os.Exit(runUpdate(args))
	case "hook":
		os.Exit(runHook(args))
	case "version", "--version", "-v":
		fmt.Println("agentpin " + version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", command)
		usage()
		os.Exit(2)
	}
}

func runInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	lock, err := BuildLock(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 1
	}
	if err := WriteLock(*root, lock); err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 1
	}
	fmt.Printf("pinned %d file(s) -> %s\n", len(lock.Files), lockName)
	for _, name := range lock.Names() {
		fmt.Println("  " + name)
	}
	return 0
}

func runVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	strict := fs.Bool("strict-pins", false, "also fail on unpinned MCP packages and hidden unicode")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	lock, err := ReadLock(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		fmt.Fprintln(os.Stderr, "run: agentpin init")
		return 2
	}
	result, err := Verify(*root, lock)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 2
	}

	fail := !result.Clean()
	fmt.Printf("agentpin verify: %d pinned, %d modified, %d added, %d removed\n",
		len(lock.Files), len(result.Modified), len(result.Added), len(result.Removed))
	for _, name := range result.Modified {
		fmt.Println("  MODIFIED " + name)
	}
	for _, name := range result.Added {
		fmt.Println("  ADDED    " + name)
	}
	for _, name := range result.Removed {
		fmt.Println("  REMOVED  " + name)
	}

	if *strict {
		if unpinned, err := CheckMCPServers(*root); err == nil {
			for _, item := range unpinned {
				fmt.Println("  UNPINNED " + item)
			}
			if len(unpinned) > 0 {
				fail = true
			}
		}
		if hidden, err := ScanTracked(*root, lock); err == nil {
			for _, item := range hidden {
				fmt.Println("  HIDDEN   " + item.String())
			}
			if len(hidden) > 0 {
				fail = true
			}
		}
	}

	if fail {
		fmt.Println("FAIL - review the change, then: agentpin update <file> (or revert it)")
		return 1
	}
	fmt.Println("OK - every tracked file matches the lock")
	return 0
}

func runDiff(args []string) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	lock, err := ReadLock(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 2
	}
	result, err := Verify(*root, lock)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 2
	}
	for _, name := range result.Modified {
		entry, hashErr := HashFile(*root, name)
		old := lock.Files[name]
		if hashErr != nil {
			fmt.Printf("~ %s  (unreadable: %v)\n", name, hashErr)
			continue
		}
		fmt.Printf("~ %s  %d -> %d bytes  %s -> %s\n", name, old.Bytes, entry.Bytes,
			short(old.SHA256), short(entry.SHA256))
	}
	for _, name := range result.Added {
		fmt.Println("+ " + name)
	}
	for _, name := range result.Removed {
		fmt.Println("- " + name)
	}
	if result.Clean() {
		fmt.Println("no changes")
	}
	return 0
}

func runUpdate(args []string) int {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: agentpin update FILE")
		return 2
	}
	name := fs.Arg(0)
	lock, err := ReadLock(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 2
	}
	entry, err := HashFile(*root, name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 1
	}
	lock.Files[name] = entry
	if err := WriteLock(*root, lock); err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 1
	}
	fmt.Printf("updated %s -> %s\n", name, short(entry.SHA256))
	return 0
}

func runHook(args []string) int {
	if len(args) == 0 || args[0] != "install" {
		fmt.Fprintln(os.Stderr, "usage: agentpin hook install [--force] [--root DIR]")
		return 2
	}
	fs := flag.NewFlagSet("hook install", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	force := fs.Bool("force", false, "replace existing hooks (they are backed up)")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	installed, err := InstallHooks(*root, *force)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentpin:", err)
		return 1
	}
	for _, name := range installed {
		fmt.Println("installed " + name)
	}
	return 0
}

func short(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}
