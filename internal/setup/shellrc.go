package setup

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Configuración de la shell elegida: su "oh my" (oh-my-zsh, oh-my-fish u
// oh-my-bash), el autocompletado y el prompt de cactus, que es como el tema
// "ys" de oh-my-zsh pero en una sola línea:
//
//	# ana at cactus in ~/Proyectos/web on git:main o [17:26:39] $
//
// Los colores son los de la paleta de la terminal (cambian con el tema).
// Los archivos de cactus van en ~/.config/cactus/shell; el .zshrc o .bashrc
// del usuario solo suma una línea que los carga, al final, así que lo que
// el usuario ponga antes (ZSH_THEME, plugins…) se respeta.

// OhMyFishURL es el repositorio de oh-my-fish: se instala como su instalador
// oficial, en ~/.local/share/omf, para que "omf install" pueda escribir ahí.
const OhMyFishURL = "https://github.com/oh-my-fish/oh-my-fish"

// localBinPath suma ~/.local/bin al PATH (una sola vez, aunque se cargue de
// nuevo): ahí compila cactus install.sh, y Arch no lo pone en el PATH. Sirve
// tal cual para bash y zsh; va antes de cualquier "return" para que también
// lo vea bash sin terminal (ssh compu cactus …).
const localBinPath = `# Programas del usuario: ahí está cactus. Arch no pone ~/.local/bin en el PATH.
case ":$PATH:" in
  *":$HOME/.local/bin:"*) ;;
  *) export PATH="$HOME/.local/bin:$PATH" ;;
esac
`

// fishPath es lo mismo para fish, en conf.d (se carga siempre).
const fishPath = `# Generado por cactus (cactus setup lo rehace): programas del usuario en el
# PATH, ahí está cactus. Arch no pone ~/.local/bin en el PATH.
contains -- $HOME/.local/bin $PATH
or set -gx PATH $HOME/.local/bin $PATH
`

const zshTheme = `# Tema de cactus para oh-my-zsh: como "ys", pero en una sola línea.
#   # usuario at compu in ~/carpeta on git:rama o [17:26:39] $
# "o" en verde: sin cambios; "x" en rojo: con cambios sin guardar en git.
# C:<código> en rojo si el último comando falló.
ZSH_THEME_GIT_PROMPT_PREFIX=" %{$fg[white]%}on%{$reset_color%} %{$fg[blue]%}git:%{$fg[cyan]%}"
ZSH_THEME_GIT_PROMPT_SUFFIX="%{$reset_color%}"
ZSH_THEME_GIT_PROMPT_DIRTY=" %{$fg[red]%}x"
ZSH_THEME_GIT_PROMPT_CLEAN=" %{$fg[green]%}o"

cactus_exit_code="%(?,,%{$fg[red]%}C:%?%{$reset_color%} )"

PROMPT="%{$terminfo[bold]$fg[blue]%}#%{$reset_color%} \
%{$fg[cyan]%}%n \
%{$fg[white]%}at \
%{$fg[green]%}%m \
%{$fg[white]%}in \
%{$terminfo[bold]$fg[yellow]%}%~%{$reset_color%}\
\$(git_prompt_info) \
%{$fg[white]%}[%*] $cactus_exit_code\
%{$terminfo[bold]$fg[red]%}$ %{$reset_color%}"
`

const zshrcTemplate = `# Generado por cactus (cactus setup lo rehace): oh-my-zsh, autocompletado
# y el prompt de cactus. Se carga desde ~/.zshrc. Para cambiar el tema o los
# plugins, ponelos en ~/.zshrc antes de la línea que carga este archivo:
#   ZSH_THEME="robbyrussell"
#   plugins=(git docker)

` + localBinPath + `
# oh-my-zsh (paquete oh-my-zsh-git; lo actualiza pacman). Si ya lo cargaste
# por tu cuenta en ~/.zshrc, no se carga dos veces.
if (( ! $+functions[omz] )) && [[ -r /usr/share/oh-my-zsh/oh-my-zsh.sh ]]; then
  export ZSH=/usr/share/oh-my-zsh
  ZSH_CUSTOM=${ZSH_CUSTOM:-%[1]s}
  ZSH_CACHE_DIR=${ZSH_CACHE_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/oh-my-zsh}
  [[ -d $ZSH_CACHE_DIR/completions ]] || mkdir -p "$ZSH_CACHE_DIR/completions"
  ZSH_THEME=${ZSH_THEME:-cactus}
  (( ${#plugins} )) || plugins=(git sudo colored-man-pages)
  DISABLE_AUTO_UPDATE=true
  source $ZSH/oh-my-zsh.sh
fi

# Completado con Tab: menú para elegir con las flechas, sin distinguir
# mayúsculas de minúsculas (los completados extra son de zsh-completions).
zstyle ':completion:*' menu select
zstyle ':completion:*' matcher-list 'm:{a-zA-Z}={A-Za-z}' 'r:|=*' 'l:|=* r:|=*'

# Sugerencias mientras escribís, de tu historial y de los completados:
# flecha derecha (o Fin) para aceptarlas.
if (( ! $+functions[_zsh_autosuggest_start] )) && [[ -r /usr/share/zsh/plugins/zsh-autosuggestions/zsh-autosuggestions.zsh ]]; then
  ZSH_AUTOSUGGEST_STRATEGY=(history completion)
  source /usr/share/zsh/plugins/zsh-autosuggestions/zsh-autosuggestions.zsh
fi

# Colores en lo que escribís (tiene que ir al final).
if (( ! $+functions[_zsh_highlight] )) && [[ -r /usr/share/zsh/plugins/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh ]]; then
  source /usr/share/zsh/plugins/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh
fi
`

const bashrcContent = `# Generado por cactus (cactus setup lo rehace): oh-my-bash, autocompletado
# y el prompt de cactus. Se carga desde ~/.bashrc.

` + localBinPath + `
[[ $- == *i* ]] || return

# ble.sh: sugerencias mientras escribís (como fish; flecha derecha para
# aceptarlas) y colores en lo que escribís.
[[ ! ${BLE_VERSION-} && -r /usr/share/blesh/ble.sh ]] && source /usr/share/blesh/ble.sh --noattach

# oh-my-bash (paquete oh-my-bash-git; lo actualiza pacman), sin tema: el
# prompt es el de cactus.
if [[ ! ${OSH-} && -r /usr/share/oh-my-bash/oh-my-bash.sh ]]; then
  OSH=/usr/share/oh-my-bash
  OSH_THEME=""
  DISABLE_AUTO_UPDATE=true
  completions=(git ssh system)
  plugins=(git sudo)
  source "$OSH/oh-my-bash.sh"
fi
# La ruta completa en el prompt, como en zsh y fish (oh-my-bash la acorta).
unset PROMPT_DIRTRIM

# Completados de los programas (bash-completion), si no se cargaron ya.
[[ ${BASH_COMPLETION_VERSINFO-} ]] || { [[ -r /usr/share/bash-completion/bash_completion ]] && source /usr/share/bash-completion/bash_completion; }
bind 'set completion-ignore-case on' 2>/dev/null
bind 'set show-all-if-ambiguous on' 2>/dev/null

# Prompt de cactus: como "ys" de oh-my-zsh, en una sola línea.
#   # usuario at compu in ~/carpeta on git:rama o [17:26:39] $
__cactus_prompt() {
  local code=$? git="" exit="" mark
  # La rama va en una variable que el prompt solo lee: bash no vuelve a
  # interpretar lo que sale de una variable, así que un nombre de rama raro
  # no se puede ejecutar.
  if __cactus_branch=$(git symbolic-ref --short HEAD 2>/dev/null || git rev-parse --short HEAD 2>/dev/null); then
    mark='\[\e[32m\]o'
    [[ -n $(git status --porcelain --ignore-submodules 2>/dev/null | head -n 1) ]] && mark='\[\e[31m\]x'
    git=' \[\e[37m\]on \[\e[34m\]git:\[\e[36m\]${__cactus_branch} '"$mark"'\[\e[0m\]'
  fi
  # Con ble.sh, el código de salida lo avisa él ("[ble: exit 1]").
  (( code != 0 )) && [[ ! ${BLE_VERSION-} ]] && exit="\[\e[31m\]C:$code\[\e[0m\] "
  PS1="\[\e[1;34m\]#\[\e[0m\] \[\e[36m\]\u \[\e[37m\]at \[\e[32m\]\h \[\e[37m\]in \[\e[1;33m\]\w\[\e[0m\]$git \[\e[37m\][\t] $exit\[\e[1;31m\]\$ \[\e[0m\]"
}
[[ $PROMPT_COMMAND == *__cactus_prompt* ]] || PROMPT_COMMAND="__cactus_prompt${PROMPT_COMMAND:+; $PROMPT_COMMAND}"

# Con if (y no con &&): así este archivo termina sin error y el primer
# prompt no muestra C:1.
if [[ ${BLE_VERSION-} ]]; then ble-attach; fi
`

const fishPrompt = `# Tema de cactus para oh-my-fish: como "ys" de oh-my-zsh, en una sola línea.
#   # usuario at compu in ~/carpeta on git:rama o [17:26:39] $
# Generado por cactus (cactus setup lo rehace). Otro tema: omf theme <nombre>.
function fish_prompt
    set -l code $status
    set -l dir (string replace -r -- '^'(string escape --style=regex -- $HOME) '~' $PWD)

    set_color -o blue; echo -n '# '
    set_color normal; set_color cyan; echo -n $USER
    set_color white; echo -n ' at '
    set_color green; echo -n (prompt_hostname)
    set_color white; echo -n ' in '
    set_color -o yellow; echo -n $dir
    set_color normal

    set -l branch (command git symbolic-ref --short HEAD 2>/dev/null; or command git rev-parse --short HEAD 2>/dev/null)
    if test -n "$branch"
        set_color white; echo -n ' on '
        set_color blue; echo -n 'git:'
        set_color cyan; echo -n $branch
        if test -n "$(command git status --porcelain --ignore-submodules 2>/dev/null | head -n 1)"
            set_color red; echo -n ' x'
        else
            set_color green; echo -n ' o'
        end
    end

    set_color white; echo -n ' ['(date +%H:%M:%S)'] '
    if test $code -ne 0
        set_color red; echo -n "C:$code "
    end
    set_color -o red; echo -n '$ '
    set_color normal
end
`

const fishGreeting = `# Tema de cactus: sin mensaje de bienvenida.
function fish_greeting
end
`

// omfConf es lo que escribe el instalador oficial de oh-my-fish.
const omfConf = `# Path to Oh My Fish install.
set -q XDG_DATA_HOME
  and set -gx OMF_PATH "$XDG_DATA_HOME/omf"
  or set -gx OMF_PATH "$HOME/.local/share/omf"

# Load Oh My Fish configuration.
source $OMF_PATH/init.fish
`

// sourceLine es la línea que carga un archivo de cactus desde el .zshrc o
// .bashrc del usuario.
func (e Env) sourceLine(path string) string {
	p := e.rel(path)
	return fmt.Sprintf(`[[ -r %s ]] && source %s  # cactus: oh-my, autocompletado y prompt`, p, p)
}

// shellConfigStep configura la shell elegida.
func shellConfigStep(ctx context.Context, e Env) ([]string, error) {
	dir := filepath.Join(e.ConfigDir, "cactus", "shell")
	switch first(e.chosen("shell")) {
	case "zsh":
		return zshConfig(e, dir)
	case "fish":
		return fishConfig(ctx, e)
	case "bash":
		return bashConfig(e, dir)
	}
	return []string{"No se eligió shell"}, nil
}

func zshConfig(e Env, dir string) ([]string, error) {
	custom := filepath.Join(dir, "oh-my-zsh")
	rc := filepath.Join(dir, "zshrc")
	a, err := writeFile(filepath.Join(custom, "themes", "cactus.zsh-theme"), zshTheme)
	if err != nil {
		return nil, err
	}
	b, err := writeFile(rc, fmt.Sprintf(zshrcTemplate, custom))
	if err != nil {
		return nil, err
	}
	c, err := ensureLine(filepath.Join(e.Home, ".zshrc"), e.sourceLine(rc), false)
	if err != nil {
		return nil, err
	}
	return done(a || b || c, "zsh con oh-my-zsh, sugerencias, colores y el prompt de cactus (en terminales nuevas)", "zsh ya estaba configurada"), nil
}

func bashConfig(e Env, dir string) ([]string, error) {
	rc := filepath.Join(dir, "bashrc")
	a, err := writeFile(rc, bashrcContent)
	if err != nil {
		return nil, err
	}
	b, err := ensureLine(filepath.Join(e.Home, ".bashrc"), e.sourceLine(rc), false)
	if err != nil {
		return nil, err
	}
	return done(a || b, "bash con oh-my-bash, ble.sh, completados y el prompt de cactus (en terminales nuevas)", "bash ya estaba configurada"), nil
}

func fishConfig(ctx context.Context, e Env) ([]string, error) {
	var out []string
	omf := filepath.Join(e.DataDir, "omf")
	if _, err := os.Stat(filepath.Join(omf, "init.fish")); err != nil {
		clone := e.Clone
		if clone == nil {
			clone = gitClone
		}
		os.RemoveAll(omf) // una copia a medias de un intento anterior
		if err := clone(ctx, OhMyFishURL, omf); err != nil {
			return nil, fmt.Errorf("no se pudo bajar oh-my-fish: %w", err)
		}
		out = append(out, "oh-my-fish en "+e.rel(omf))
	}

	theme := filepath.Join(e.ConfigDir, "omf", "themes", "cactus")
	changed := false
	for path, content := range map[string]string{
		filepath.Join(e.ConfigDir, "fish", "conf.d", "omf.fish"):         omfConf,
		filepath.Join(e.ConfigDir, "fish", "conf.d", "cactus-path.fish"): fishPath,
		filepath.Join(theme, "fish_prompt.fish"):                         fishPrompt,
		filepath.Join(theme, "fish_greeting.fish"):                       fishGreeting,
	} {
		c, err := writeFile(path, content)
		if err != nil {
			return out, err
		}
		changed = changed || c
	}
	// El tema y el canal de oh-my-fish son del usuario: solo se ponen la
	// primera vez (después "omf theme <nombre>" los cambia).
	for name, content := range map[string]string{"theme": "cactus\n", "channel": "stable\n"} {
		path := filepath.Join(e.ConfigDir, "omf", name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if _, err := writeFile(path, content); err != nil {
			return out, err
		}
		changed = true
	}
	if changed {
		out = append(out, "fish con oh-my-fish y el tema de cactus (en terminales nuevas)")
	}
	if len(out) == 0 {
		out = []string{"fish ya estaba configurada"}
	}
	return out, nil
}

// gitClone baja un repositorio (solo la última versión).
func gitClone(ctx context.Context, url, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := exec.CommandContext(ctx, "git", "clone", "--depth", "1", url, dst).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
