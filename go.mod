module github.com/luisfurquim/wings

go 1.26.0

toolchain go1.27.5

require github.com/luisfurquim/goose v0.1.0

require (
	github.com/fsnotify/fsnotify v1.10.1
	golang.org/x/crypto v0.60.0
	golang.org/x/mod v0.42.0
	golang.org/x/net v0.64.0
	golang.org/x/text v0.44.0
)

require golang.org/x/sys v0.50.0 // indirect

// These releases wrongly shipped the local-dev go.work in the module zip; its
// sub-module `use` entries are missing from the zip, so building gen_i18n from
// the cached wings tree fails. Fixed in v0.16.5-alpha (go.work untracked).
retract (
	v0.16.4-alpha
	v0.16.3-alpha
)
