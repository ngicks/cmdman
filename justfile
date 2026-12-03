# Tasks spanning the Go modules of this repository.

modules := "cmdmanlib cmdmancli"
lib := "github.com/ngicks/cmdman/cmdmanlib"
# kama cuts the releases. kamacli has no tags, so a pseudo-version pins it.
kama := "github.com/ngicks/kama/kamacli/cmd/kama@v0.0.0-20261129042046-a8a2b0658a2f"

default:
    @just --list

# Create or update a local go.work using every module. go.work is not
# committed, so each checkout creates its own.
#
# The go command reads the go.mod of the cmdmanlib version cmdmancli requires
# even in workspace mode. The versioned replace lets a checkout build while
# that version is not fetchable yet, e.g. before the commit it names is pushed.
work:
    test -f go.work || go work init
    go work use {{modules}}
    go work edit -replace "{{lib}}@$(awk '$1 == "{{lib}}" { print $2 }' cmdmancli/go.mod)=./cmdmanlib"

# Tidy every module. cmdmancli resolves cmdmanlib at the version its go.mod
# requires, so tidying it needs that version to be fetchable.
tidy:
    for m in {{modules}}; do (cd $m && go mod tidy); done

# Regenerate generated sources: the protobuf code, the sqlc queries and the
# partial variant of config.Config (kama-simple with cmdmanlib/kama.yaml).
# go generate is limited to cmdman/ because third_party carries upstream
# generators whose output is not part of the copies.
generate:
    cd cmdmanlib/api && buf generate
    cd cmdmanlib && go generate ./cmdman/...

# Build every module, then the cmdman binary into bin/cmdman.
build:
    for m in {{modules}}; do (cd $m && go build ./...); done
    cd cmdmancli && go build -o ../bin/cmdman ./cmd/cmdman

test:
    for m in {{modules}}; do (cd $m && go test ./...); done

# Run only the black-box tests. TestMain builds the binary itself.
e2e:
    cd cmdmancli && go test ./e2e/...

# Format with the project's golangci-lint formatters.
fmt:
    for m in {{modules}}; do (cd $m && golangci-lint fmt ./...); done

lint:
    for m in {{modules}}; do (cd $m && golangci-lint run ./...); done

vet:
    for m in {{modules}}; do (cd $m && go vet -vettool="$(command -v ngcheckers)" ./...); done

check: fmt lint vet test

# Cut a release of one module with kama bump-libver, tagged <module>/<version>.
#
# Release the two modules in this order:
#
#	1. Release cmdmanlib: just release cmdmanlib --release (tag cmdmanlib/vX.Y.Z).
#	2. In cmdmancli, require that tag and commit the change:
#	   go get github.com/ngicks/cmdman/cmdmanlib@vX.Y.Z && go mod tidy
#	3. Release cmdmancli: just release cmdmancli --release.
#
# Between releases, cmdmancli requires cmdmanlib by the pseudo-version of a
# pushed commit.
#
# Examples:
#
#	just release cmdmancli --release
#	just release cmdmanlib --dry-run --release
#
# bump-libver requires a clean work tree unless --dry-run or --no-commit.
release module *flags:
    go run {{kama}} bump-libver {{flags}} {{module}}
