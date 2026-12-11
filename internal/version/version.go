package version

// Version is the r2d2 release. install.sh stamps the commit beside it, not
// into it.
var (
	Version    = "2.0.0"
	Commit     = ""
	SourceHash = ""
	BuildTime  = ""
)

// String is the version printed by the r2d2 binary: the semantic version
// alone. The commit stamped into Commit is not part of it.
func String() string {
	return Version
}
