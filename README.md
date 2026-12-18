# pkgwatch

Check local Arch PKGBUILDs against releases on GitHub and GitLab.

```sh
go build -o pkgwatch .
./pkgwatch ./packages/*
./pkgwatch --json ./packages/*
```

With no path, pkgwatch checks the PKGBUILD in the current directory, or
looks for PKGBUILDs in its immediate subdirectories. It reads the files
without executing them. The parser handles simple literal values; it
does not evaluate Bash expressions. Version comparison is numeric and
does not implement every pacman version rule.

Successfully checked updates go to stdout. If a selected package cannot
be checked, pkgwatch reports the failure on stderr and exits with status 1,
but still prints the results from successful checks.

```sh
go test ./...
```
