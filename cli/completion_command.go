package cli

import (
	"fmt"
	"sort"
	"strings"
)

func init() {
	register("completion", command{
		summary: "a shell completion script for bash or zsh",
		usage:   "hoistwright completion bash|zsh",
		run:     runCompletion,
	})
}

// names lists the commands in order.
func names() []string {
	out := make([]string, 0, len(commands))
	for n := range commands {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func optionWords(cmd string) string {
	var words []string
	for _, f := range optionsOf(cmd) {
		words = append(words, "--"+f.Name)
	}
	return strings.Join(words, " ")
}

func runCompletion(e env, args []string) error {
	fs := flags("completion")
	shells, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(shells) != 1 {
		return usagef("name one shell, bash or zsh")
	}
	var b strings.Builder
	switch shells[0] {
	case "bash":
		b.WriteString("# hoistwright completion for bash: source this file, or put it in bash_completion.d\n")
		b.WriteString("_hoistwright() {\n  local cur=${COMP_WORDS[COMP_CWORD]}\n  if [ \"$COMP_CWORD\" -eq 1 ]; then\n")
		fmt.Fprintf(&b, "    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n", strings.Join(append(names(), "help", "version"), " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = help ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n", strings.Join(append(names(), topicNames()...), " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = explain ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n", strings.Join(noteNames(), " "))
		b.WriteString("  case ${COMP_WORDS[1]} in\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %s) opts=%q ;;\n", n, optionWords(n))
		}
		b.WriteString("    *) opts=\"\" ;;\n  esac\n")
		b.WriteString("  if [[ $cur == -* ]]; then\n    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n  else\n    COMPREPLY=($(compgen -f -- \"$cur\"))\n  fi\n}\n")
		b.WriteString("complete -o filenames -F _hoistwright hoistwright\n")
	case "zsh":
		b.WriteString("#compdef hoistwright\n# hoistwright completion for zsh: put this file on your fpath as _hoistwright\n")
		b.WriteString("_hoistwright() {\n  local -a cmds\n  cmds=(\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %q\n", n+":"+commands[n].summary)
		}
		b.WriteString("  )\n  if (( CURRENT == 2 )); then\n    _describe command cmds\n    return\n  fi\n  case $words[2] in\n")
		for _, n := range names() {
			if n == "explain" {
				fmt.Fprintf(&b, "    explain) _values topic %s ;;\n", strings.Join(noteNames(), " "))
				continue
			}
			fmt.Fprintf(&b, "    %s) _arguments %s '*:file:_files' ;;\n", n, zshOptions(n))
		}
		b.WriteString("  esac\n}\n_hoistwright \"$@\"\n")
	default:
		return usagef("no completion for %q; bash or zsh", shells[0])
	}
	_, err = fmt.Fprint(e.stdout, b.String())
	return err
}

func zshOptions(cmd string) string {
	var parts []string
	for _, f := range optionsOf(cmd) {
		u := strings.NewReplacer("'", "", "[", "(", "]", ")", ":", " ").Replace(f.Usage)
		parts = append(parts, fmt.Sprintf("'--%s[%s]'", f.Name, u))
	}
	return strings.Join(parts, " ")
}

// topicNames lists the help topics in order.
func topicNames() []string {
	out := make([]string, 0, len(topics))
	for n := range topics {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// noteNames lists the explain topics in order.
func noteNames() []string {
	out := make([]string, 0, len(notes))
	for n := range notes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
