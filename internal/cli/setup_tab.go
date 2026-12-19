package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

// `sudo karvi setup tab` places the bash
// completion function under the completions directory the bash-completion
// package reads, so every operator's shell completes karvi's words, and
// karvi-prune's (17.1) and karvi-audit's, from the next login. The function is the one
// constant below, which the tests and the suite drive as well, so the
// installed script and the tested one are the same bytes.

// completionScript is the bash function, one for the three commands (karvi,
// karvi-prune, and karvi-audit). It rejoins words the shell split at
// = or : (so --set=KEY and name:router1 stay one word), hands the line to
// the hidden word of the command being completed ($1, the command as bash
// names it, so the executable the operator is completing answers), and
// reads the answer: candidates, one per line, and the :files directive that
// asks for file names. With no candidate, bash-completion's file generator
// makes the names from the path: the word, or the text after the first = of
// --opt=PATH (the --opt= goes back before each name). bash replaces only
// its own word ($2), so each candidate loses the text before it. readline
// adds a / to a candidate that names a directory as it stands; the function
// adds it to any other directory's candidate (cut, or after --opt=). A
// single candidate ending in = or / takes no space, so a --set KEY= waits
// for its value. bash-completion 2.11 (Ubuntu 24.04) has the two library
// functions under their older names alone, and _filedir takes its path from
// cur; a later version keeps those names only in a file a shell may skip, so
// they are the second choice. 2.11's _init_completion also reads split, which
// is local and empty here, so that an operator's variable of that name does
// not reach it.
const completionScript = `# karvi bash completion, written by: sudo karvi setup tab
# The candidates come from the executable being completed ($1: karvi,
# karvi-prune, or karvi-audit, each through its hidden word __complete),
# never from this file, so it needs no change when their words change.
_karvi() {
  local cur prev words cword split=
  local init=_comp_initialize
  declare -F $init >/dev/null || init=_init_completion
  $init -n =: || return
  local IFS=$'\n' out line files= i path fpre=
  out=$("$1" __complete "$cword" "${words[@]}" 2>/dev/null) || return
  COMPREPLY=()
  for line in $out; do
    if [ "$line" = ':files' ]; then files=1; else COMPREPLY+=("$line"); fi
  done
  local pre=${cur%"$2"}
  pre=${pre%[\'\"]}
  if [ -n "$files" ] && [ ${#COMPREPLY[@]} -eq 0 ]; then
    [[ $cur != -?*=* ]] || fpre=${cur%%=*}=
    if [ $init = _comp_initialize ]; then
      _comp_compgen -c "${cur#"$fpre"}" filedir
    else
      cur=${cur#"$fpre"} _filedir
    fi
    for i in "${!COMPREPLY[@]}"; do
      path=${COMPREPLY[i]} COMPREPLY[i]=$fpre$path
      [ "${COMPREPLY[i]#"$pre"}" = "$path" ] || [ ! -d "${path/#\~\//"$HOME"/}" ] || COMPREPLY[i]+=/
    done
  fi
  [ -z "$pre" ] || COMPREPLY=("${COMPREPLY[@]#"$pre"}")
  if [ ${#COMPREPLY[@]} -eq 1 ] && [[ ${COMPREPLY[0]} == *[=/] ]]; then
    compopt -o nospace
  fi
}
complete -F _karvi karvi
complete -F _karvi karvi-prune
complete -F _karvi karvi-audit
`

// completionMarker is the first line of every script karvi wrote: a file at
// the path without it is the site's own and is left as it is.
var completionMarker = strings.SplitN(completionScript, "\n", 2)[0]

// completionDir is where bash-completion reads site files; a test points it
// elsewhere. The file's name is the command's, as the package expects.
var completionDir = "/etc/bash_completion.d"

// completionLibrary is the bash-completion package's own file: present, the
// package is installed. A test points it elsewhere.
var completionLibrary = "/usr/share/bash-completion/bash_completion"

const (
	completionMode    os.FileMode = 0o644
	completionDirMode os.FileMode = 0o755
)

// setupTab is `sudo karvi setup tab`: as root, write completionScript to
// completionDir/karvi and report it as created, exists (the same bytes), or
// updated (an older karvi script, replaced: the file is karvi's). A file
// without the marker is the site's and is reported and left
// (setup_completion_mismatch). Some bash-completion packages read
// completionDir and do not make it: where the package is installed it is made
// and reported too. Without the package nothing is created
// (setup_completion_dir_missing).
func setupTab(inv *Invocation, streams app.IO) int {
	path := filepath.Join(completionDir, "karvi")
	if !setupIsRoot() {
		return inv.Global.usageError(streams.Stderr, "setup_requires_root", "karvi setup tab writes %s as root: run it as sudo karvi setup tab", path)
	}
	fi, err := os.Lstat(completionDir)
	if _, noLibrary := os.Stat(completionLibrary); os.IsNotExist(err) && noLibrary == nil {
		if err := osutil.MakeDirectories(completionDir, completionDirMode); err != nil {
			return inv.Global.reportError(streams.Stderr, "setup_completion_write_failed", errorcodes.Errorf("setup_completion_write_failed", "%v", err))
		}
		if !inv.Global.quiet {
			fmt.Fprintf(streams.Stdout, "%-8s %s  mode %04o\n", "created", completionDir, completionDirMode)
		}
	} else if err != nil {
		return inv.Global.usageError(streams.Stderr, "setup_completion_dir_missing", "the completions directory %s is not present: install the bash-completion package, which reads it, then run sudo karvi setup tab again", completionDir)
	} else if !fi.IsDir() {
		return inv.Global.usageError(streams.Stderr, "setup_completion_dir_missing", "%s exists and is not a folder", completionDir)
	}
	state := "created"
	if data, err := os.ReadFile(path); err == nil {
		switch {
		case bytes.Equal(data, []byte(completionScript)):
			state = "exists"
		case strings.HasPrefix(string(data), completionMarker+"\n"):
			state = "updated"
		default:
			return inv.Global.reportError(streams.Stderr, "setup_completion_mismatch", errorcodes.Errorf("setup_completion_mismatch", "%s exists and is not a script karvi wrote; nothing was changed: move the site's file aside to let karvi place its own", path))
		}
	} else if !os.IsNotExist(err) {
		return inv.Global.reportError(streams.Stderr, "setup_completion_write_failed", errorcodes.Errorf("setup_completion_write_failed", "%s: %v", path, err))
	}
	if state != "exists" {
		if err := writeSiteFile(path, completionScript, completionMode); err != nil {
			return inv.Global.reportError(streams.Stderr, "setup_completion_write_failed", errorcodes.Errorf("setup_completion_write_failed", "write %s: %v", path, err))
		}
	}
	if !inv.Global.quiet {
		fmt.Fprintf(streams.Stdout, "%-8s %s  mode %04o\n", state, path, completionMode)
	}
	return 0
}

// writeSiteFile writes a file setup places under /etc (the completion
// script, the tmpfiles rule) whole at mode, replacing a file in place: a
// reader of the old file sees the old or the new content, never a part.
func writeSiteFile(path, content string, mode os.FileMode) error {
	tmp := path + ".karvi-tmp"
	if err := os.WriteFile(tmp, []byte(content), mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
