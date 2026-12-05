.pragma library

// Diseño de la barra: tres zonas (left, center, right), cada una con grupos
// de módulos; cada grupo se ve como una píldora. Ejemplo:
//   { left: [["workspaces"]], center: [["clock"]],
//     right: [["network", "volume", "battery"], ["tuna"]] }
// Estas funciones no cambian lo que reciben: devuelven un diseño nuevo.

var zones = ["left", "center", "right"];

function clone(layout) {
    var out = {};
    for (var z = 0; z < zones.length; z++) {
        var groups = (layout && layout[zones[z]]) || [];
        out[zones[z]] = groups.map(function (g) {
            return g.slice();
        });
    }
    return out;
}

// Deja un diseño válido: solo módulos conocidos, cada uno una vez y sin
// grupos vacíos. Un módulo suelto (sin grupo) se toma como un grupo propio.
function normalize(layout, known) {
    var seen = {};
    var out = {};
    for (var z = 0; z < zones.length; z++) {
        var groups = (layout && Array.isArray(layout[zones[z]])) ? layout[zones[z]] : [];
        out[zones[z]] = [];
        for (var i = 0; i < groups.length; i++) {
            var g = Array.isArray(groups[i]) ? groups[i] : [groups[i]];
            var kept = g.filter(function (id) {
                if (typeof id !== "string" || known.indexOf(id) < 0 || seen[id])
                    return false;
                seen[id] = true;
                return true;
            });
            if (kept.length > 0)
                out[zones[z]].push(kept);
        }
    }
    return out;
}

// Dónde está un módulo: { zone, group, index }, o null.
function find(layout, id) {
    for (var z = 0; z < zones.length; z++) {
        var groups = layout[zones[z]] || [];
        for (var g = 0; g < groups.length; g++) {
            var i = groups[g].indexOf(id);
            if (i >= 0)
                return {
                    zone: zones[z],
                    group: g,
                    index: i
                };
        }
    }
    return null;
}

function contains(layout, id) {
    return find(layout, id) !== null;
}

function cleanup(layout) {
    for (var z = 0; z < zones.length; z++)
        layout[zones[z]] = layout[zones[z]].filter(function (g) {
            return g.length > 0;
        });
    return layout;
}

function remove(layout, id) {
    var out = clone(layout);
    var at = find(out, id);
    if (at)
        out[at.zone][at.group].splice(at.index, 1);
    return cleanup(out);
}

// Agrega un módulo como píldora propia al final de una zona (si ya estaba,
// lo mueve ahí).
function add(layout, id, zone) {
    var out = remove(layout, id);
    out[zone].push([id]);
    return out;
}

// Mueve un módulo un lugar a la izquierda (dir -1) o a la derecha (dir 1):
// dentro de su grupo intercambia con el vecino; en el borde del grupo sale
// a una píldora propia; si ya estaba solo, salta al otro lado de la píldora
// vecina; en el borde de la zona pasa a la zona de al lado.
function move(layout, id, dir) {
    var out = clone(layout);
    var at = find(out, id);
    if (!at)
        return out;
    var groups = out[at.zone];
    var group = groups[at.group];
    var j = at.index + dir;
    if (j >= 0 && j < group.length) {
        group[at.index] = group[j];
        group[j] = id;
        return out;
    }
    if (group.length > 1) {
        group.splice(at.index, 1);
        groups.splice(dir < 0 ? at.group : at.group + 1, 0, [id]);
        return out;
    }
    var k = at.group + dir;
    if (k >= 0 && k < groups.length) {
        groups[at.group] = groups[k];
        groups[k] = group;
        return out;
    }
    var z = zones.indexOf(at.zone) + dir;
    if (z < 0 || z >= zones.length)
        return out;
    groups.splice(at.group, 1);
    if (dir < 0)
        out[zones[z]].push([id]);
    else
        out[zones[z]].unshift([id]);
    return out;
}

// Pone un módulo en un lugar exacto (lo usa el arrastrar y soltar): con
// group >= 0, dentro de esa píldora en la posición index; con group -1, en
// una píldora nueva que queda en la posición index de la zona. Los índices
// son los del diseño antes de mover el módulo. Sirve también para uno que
// no estaba en la barra.
function place(layout, id, zone, group, index) {
    var mark = "\u0000";
    var out = clone(layout);
    var groups = out[zone];
    if (!groups)
        return out;
    if (group >= 0 && group < groups.length)
        groups[group].splice(Math.max(0, Math.min(index, groups[group].length)), 0, mark);
    else
        groups.splice(Math.max(0, Math.min(index, groups.length)), 0, [mark]);
    for (var z = 0; z < zones.length; z++)
        out[zones[z]] = out[zones[z]].map(function (g) {
            return g.filter(function (m) {
                return m !== id;
            }).map(function (m) {
                return m === mark ? id : m;
            });
        });
    return cleanup(out);
}

// Pasa el módulo a la zona de al lado (dir -1: izquierda, 1: derecha), en
// una píldora propia al final. En el borde de la barra no se mueve.
function moveZone(layout, id, dir) {
    var at = find(layout, id);
    if (!at)
        return clone(layout);
    var z = zones.indexOf(at.zone) + dir;
    if (z < 0 || z >= zones.length)
        return clone(layout);
    var out = remove(layout, id);
    out[zones[z]].push([id]);
    return out;
}

// Mueve el módulo un lugar antes (dir -1) o después (dir 1) dentro de su
// zona: en su píldora intercambia con el vecino; en el borde de la píldora
// sale a una propia (o, si ya estaba solo, pasa al otro lado de la vecina).
function step(layout, id, dir) {
    var out = clone(layout);
    var at = find(out, id);
    if (!at)
        return out;
    var groups = out[at.zone];
    var group = groups[at.group];
    var j = at.index + dir;
    if (j >= 0 && j < group.length) {
        group[at.index] = group[j];
        group[j] = id;
        return out;
    }
    if (group.length > 1) {
        group.splice(at.index, 1);
        groups.splice(dir < 0 ? at.group : at.group + 1, 0, [id]);
        return out;
    }
    var k = at.group + dir;
    if (k < 0 || k >= groups.length)
        return out;
    groups[at.group] = groups[k];
    groups[k] = group;
    return out;
}

// Junta la píldora del módulo con la de su izquierda.
function joinPrevious(layout, id) {
    var out = clone(layout);
    var at = find(out, id);
    if (!at || at.group === 0)
        return out;
    var groups = out[at.zone];
    groups[at.group - 1] = groups[at.group - 1].concat(groups[at.group]);
    groups.splice(at.group, 1);
    return out;
}

// Saca al módulo de su píldora y lo deja en una propia, justo después.
function split(layout, id) {
    var out = clone(layout);
    var at = find(out, id);
    if (!at || out[at.zone][at.group].length < 2)
        return out;
    var groups = out[at.zone];
    groups[at.group].splice(at.index, 1);
    groups.splice(at.group + 1, 0, [id]);
    return out;
}

// Qué se puede hacer con un módulo, para habilitar los botones.
function can(layout, id) {
    var at = find(layout, id);
    if (!at)
        return {
            left: false,
            right: false,
            join: false,
            split: false,
            zoneLeft: false,
            zoneRight: false,
            before: false,
            after: false
        };
    var groups = layout[at.zone];
    var group = groups[at.group];
    var first = at.zone === "left" && at.group === 0 && at.index === 0 && groups[0].length === 1;
    var last = at.zone === "right" && at.group === groups.length - 1 && at.index === groups[at.group].length - 1 && groups[at.group].length === 1;
    return {
        left: !first,
        right: !last,
        join: at.group > 0,
        split: groups[at.group].length > 1,
        zoneLeft: at.zone !== "left",
        zoneRight: at.zone !== "right",
        before: at.index > 0 || at.group > 0,
        after: at.index < group.length - 1 || at.group < groups.length - 1
    };
}
