package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// TmuxSession es la sesión a la que vuelve siempre Mod+Enter.
const TmuxSession = "main"

// tmuxConfig son los atajos de la configuración de tmux de Omarchy
// (github.com/basecamp/omarchy, licencia MIT, Copyright (c) David Heinemeier
// Hansson). cactus cambia el azul de la barra por el verde de la paleta de la
// terminal, que sigue al tema elegido.
const tmuxConfig = `# Generado por cactus. No lo edites: se regenera con cactus setup.
# Atajos basados en la configuración de tmux de Omarchy (MIT,
# Copyright (c) David Heinemeier Hansson).

# Prefijo: Ctrl+Espacio (Ctrl+B también funciona)
set -g prefix C-Space
set -g prefix2 C-b
bind C-Space send-prefix

# Recargar la configuración
bind q source-file {{MAIN}} \; display "Configuración recargada"

# Modo vi para copiar
setw -g mode-keys vi
bind -T copy-mode-vi v send -X begin-selection
bind -T copy-mode-vi y send -X copy-selection-and-cancel

# Paneles
bind -n M-Enter split-window -v -c "#{pane_current_path}"
bind -n M-S-Enter split-window -h -c "#{pane_current_path}"
bind -n M-Escape kill-pane

bind h split-window -v -c "#{pane_current_path}"
bind v split-window -h -c "#{pane_current_path}"
bind x kill-pane

bind -n C-M-Left select-pane -L
bind -n C-M-Right select-pane -R
bind -n C-M-Up select-pane -U
bind -n C-M-Down select-pane -D

bind -n C-M-S-Left resize-pane -L 5
bind -n C-M-S-Down resize-pane -D 5
bind -n C-M-S-Up resize-pane -U 5
bind -n C-M-S-Right resize-pane -R 5

# Ventanas
bind r command-prompt -I "#W" "rename-window -- '%%'"
bind c new-window -c "#{pane_current_path}"
bind k kill-window

bind -n M-1 select-window -t 1
bind -n M-2 select-window -t 2
bind -n M-3 select-window -t 3
bind -n M-4 select-window -t 4
bind -n M-5 select-window -t 5
bind -n M-6 select-window -t 6
bind -n M-7 select-window -t 7
bind -n M-8 select-window -t 8
bind -n M-9 select-window -t 9

bind -n M-Left select-window -t -1
bind -n M-Right select-window -t +1
bind -n M-S-Left swap-window -t -1 \; select-window -t -1
bind -n M-S-Right swap-window -t +1 \; select-window -t +1

# Sesiones
bind R command-prompt -I "#S" "rename-session -- '%%'"
bind C new-session -c "#{pane_current_path}"
bind K kill-session
bind P switch-client -p
bind N switch-client -n

bind -n M-Up switch-client -p
bind -n M-Down switch-client -n

# General
set -g default-terminal "tmux-256color"
set -ag terminal-overrides ",*:RGB"
set -g mouse on
set -g base-index 1
setw -g pane-base-index 1
set -g renumber-windows on
set -g history-limit 50000
set -sg escape-time 10
set -g focus-events on
set -g set-clipboard on
set -g allow-passthrough on
setw -g aggressive-resize on
set -g detach-on-destroy off
set -g extended-keys on
set -gq extended-keys-format csi-u  # tmux 3.5+; -q la ignora en versiones viejas
set -ag terminal-features "xterm-kitty:extkeys"

# Barra de estado
set -g status-position top
set -g status-interval 5
set -g status-left-length 30
set -g status-right-length 50
set -g window-status-separator ""
set -gw automatic-rename on
set -gw automatic-rename-format '#{b:pane_current_path}'
set -g set-titles on
set -g set-titles-string '#h:#W'

# Colores: usa la paleta de la terminal, que cactus pone según el tema
set -g status-style "bg=default,fg=default"
set -g status-left "#[fg=black,bg=green,bold] #S #[bg=default] "
set -g status-right "#[fg=green]#{?pane_in_mode,COPY ,}#{?client_prefix,PREFIX ,}#{?window_zoomed_flag,ZOOM ,}#[fg=brightblack]#h "
set -g window-status-format "#[fg=brightblack] #I:#W "
set -g window-status-current-format "#[fg=green,bold] #I:#W "
set -g pane-border-style "fg=brightblack"
set -g pane-active-border-style "fg=green"
set -g message-style "bg=default,fg=green"
set -g message-command-style "bg=default,fg=green"
set -g mode-style "bg=green,fg=black"
setw -g clock-mode-colour green
`

// tmuxMainConfig devuelve el archivo que tmux lee: si existe ~/.tmux.conf
// tiene prioridad; si no, ~/.config/tmux/tmux.conf.
func tmuxMainConfig(e Env) string {
	legacy := filepath.Join(e.Home, ".tmux.conf")
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return filepath.Join(e.ConfigDir, "tmux", "tmux.conf")
}

// tmuxStep escribe la configuración de cactus y la carga desde la del
// usuario. La línea source-file va al final, así lo de cactus pisa lo
// anterior y lo que el usuario agregue después pisa a cactus.
func tmuxStep(_ context.Context, e Env) ([]string, error) {
	main := tmuxMainConfig(e)
	path := filepath.Join(e.ConfigDir, "tmux", "cactus.conf")
	changed, err := writeFile(path, strings.ReplaceAll(tmuxConfig, "{{MAIN}}", main))
	if err != nil {
		return nil, err
	}
	out := done(changed, "Atajos de Omarchy en "+e.rel(path), e.rel(path)+" ya estaba al día")
	added, err := ensureLine(main, "source-file "+path, false)
	if err != nil {
		return out, err
	}
	if added {
		out = append(out, "Cargado desde "+e.rel(main))
	}
	return out, nil
}
