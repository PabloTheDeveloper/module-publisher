# Module Publisher

Don't remember release naming rules - use module-publisher instead!


# Tasks
- [x] Going through https://go.dev/doc/modules/publishing
- [x] for https://go.dev/doc/modules/version-numbers make it so golang program prompts the user about it.
- [x] Implement below:
```
go mod tidy
go test ./...
git commit -m "mymodule: changes for v0.1.0"
git tag v0.1.0
git push origin v0.1.0

GOPROXY=proxy.golang.org go list -m example.com/mymodule@v0.1.0
```
- [ ] Make it easier to test manually
- [ ] Make it chose which files to add
- [ ] Make it diff each file

