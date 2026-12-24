# Mit "source tools/env.sh" laden (bash oder zsh, im Wurzelordner des Repos).
# Stellt die Go-Version aus src/go.mod vor PATH, weil kaiju sie selbst nicht lädt.
_goroot="$(cd src && GOTOOLCHAIN=auto go env GOROOT)" && export PATH="$_goroot/bin:$PATH"
unset _goroot
