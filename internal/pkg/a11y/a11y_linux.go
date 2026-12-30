//go:build linux && !android

package a11y

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

// The object paths, interfaces and numbers are those of at-spi2-core's D-Bus protocol.
const (
	rootPath    = dbus.ObjectPath("/org/a11y/atspi/accessible/root")
	framePath   = dbus.ObjectPath("/org/a11y/atspi/accessible/window")
	cachePath   = dbus.ObjectPath("/org/a11y/atspi/cache")
	nodePrefix  = "/org/a11y/atspi/accessible/node"
	ifaceAccess = "org.a11y.atspi.Accessible"
	ifaceApp    = "org.a11y.atspi.Application"
	ifaceComp   = "org.a11y.atspi.Component"
	ifaceAction = "org.a11y.atspi.Action"
	ifaceProps  = "org.freedesktop.DBus.Properties"

	roleFrame, roleLabel, rolePassword, roleButton, roleApplication, roleEntry = uint32(23), uint32(29), uint32(40), uint32(43), uint32(75), uint32(79)

	stateActive, stateEditable, stateEnabled, stateFocusable, stateFocused = 1, 7, 8, 11, 12
	stateSensitive, stateShowing, stateVisible                             = 24, 25, 30
)

// ref names an object of a program on the bus.
type ref struct {
	Bus  string
	Path dbus.ObjectPath
}

// Tree is Sandi's place on the accessibility bus: an application with one window and a flat list of nodes.
type Tree struct {
	conn  *dbus.Conn
	app   string
	press func(id uint64)

	mu     sync.Mutex
	parent ref
	id     int32
	title  string
	active bool
	nodes  []Node
}

// Join connects to the accessibility bus, if a screen reader or another such tool is on. press is called, on
// another goroutine, when the tool presses a node.
func Join(app string, _ uintptr, press func(id uint64)) (*Tree, error) {
	session, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	launcher := session.Object("org.a11y.Bus", "/org/a11y/bus")
	on := false
	for _, name := range []string{"ScreenReaderEnabled", "IsEnabled"} {
		if v, err := launcher.GetProperty("org.a11y.Status." + name); err == nil && v.Value() == true {
			on = true
		}
	}
	if !on {
		return nil, ErrOff
	}
	var address string
	if err := launcher.Call("org.a11y.Bus.GetAddress", 0).Store(&address); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(address, "unix:") {
		return nil, errors.New("a11y: the accessibility bus is not local")
	}
	conn, err := dbus.Connect(address)
	if err != nil {
		return nil, err
	}
	t := &Tree{conn: conn, app: app, press: press, active: true}
	if err := t.export(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	registry := conn.Object("org.a11y.atspi.Registry", rootPath)
	if err := registry.Call("org.a11y.atspi.Socket.Embed", 0, t.ref(rootPath)).Store(&t.parent); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return t, nil
}

// Show replaces the window's title and nodes and tells the tool what came, went and got the focus.
func (t *Tree) Show(title string, nodes []Node) {
	t.mu.Lock()
	old := t.nodes
	t.title, t.nodes = title, slices.Clone(nodes)
	t.mu.Unlock()
	for i, n := range old {
		if !slices.ContainsFunc(nodes, func(o Node) bool { return o.ID == n.ID }) {
			t.emit(framePath, "Object.ChildrenChanged", "remove", i, t.ref(path(n.ID)))
		}
	}
	for i, n := range nodes {
		at := slices.IndexFunc(old, func(o Node) bool { return o.ID == n.ID })
		if at < 0 {
			t.emit(framePath, "Object.ChildrenChanged", "add", i, t.ref(path(n.ID)))
		}
		if n.Focused && (at < 0 || !old[at].Focused) {
			t.emit(path(n.ID), "Object.StateChanged", "focused", 1, int32(0))
		}
	}
}

// Activate tells the tool that the window came to the front or left it.
func (t *Tree) Activate(on bool) {
	t.mu.Lock()
	t.active = on
	t.mu.Unlock()
	name, set := "Window.Deactivate", 0
	if on {
		name, set = "Window.Activate", 1
	}
	t.emit(framePath, name, "", 0, int32(0))
	t.emit(framePath, "Object.StateChanged", "active", set, int32(0))
}

func path(id uint64) dbus.ObjectPath { return dbus.ObjectPath(fmt.Sprint(nodePrefix, id)) }

func (t *Tree) ref(p dbus.ObjectPath) ref { return ref{t.conn.Names()[0], p} }

func (t *Tree) emit(p dbus.ObjectPath, event, detail string, d1 int, value any) {
	_ = t.conn.Emit(p, "org.a11y.atspi.Event."+event, detail, int32(d1), int32(0), dbus.MakeVariant(value), map[string]dbus.Variant{}) // #nosec G115 -- an index on one screen
}

// object is what the methods below need to know of the object a call is for.
type object struct {
	name     string
	role     uint32
	roleName string
	parent   ref
	index    int32
	children []ref
	states   []int
	ifaces   []string
	node     Node
}

// find describes the object at the path a message was sent to.
func (t *Tree) find(m dbus.Message) (object, *dbus.Error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	at, _ := m.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
	shown := []int{stateEnabled, stateSensitive, stateShowing, stateVisible}
	switch at {
	case rootPath:
		return object{name: t.app, role: roleApplication, roleName: "application", parent: t.parent, index: -1, children: []ref{t.ref(framePath)}, states: shown, ifaces: []string{ifaceAccess, ifaceApp}}, nil
	case framePath:
		o := object{name: t.title, role: roleFrame, roleName: "frame", parent: t.ref(rootPath), states: shown, ifaces: []string{ifaceAccess, ifaceComp}}
		if t.active {
			o.states = append(o.states, stateActive)
		}
		for _, n := range t.nodes {
			o.children = append(o.children, t.ref(path(n.ID)))
			o.node.W, o.node.H = max(o.node.W, n.X+n.W), max(o.node.H, n.Y+n.H)
		}
		return o, nil
	}
	for i, n := range t.nodes {
		if path(n.ID) != at {
			continue
		}
		o := object{name: n.Name, role: roleLabel, roleName: "label", parent: t.ref(framePath), index: int32(i), states: append(shown, stateFocusable), ifaces: []string{ifaceAccess, ifaceComp, ifaceAction}, node: n} // #nosec G115 -- an index on one screen
		switch n.Kind {
		case Button:
			o.role, o.roleName = roleButton, "push button"
		case Field:
			o.role, o.roleName, o.states = roleEntry, "entry", append(o.states, stateEditable)
		case SecretField:
			o.role, o.roleName, o.states = rolePassword, "password text", append(o.states, stateEditable)
		}
		if n.Focused {
			o.states = append(o.states, stateFocused)
		}
		return o, nil
	}
	return object{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownObject", []any{"no longer on screen"})
}

// property is one property of an object, on any of the interfaces.
func (t *Tree) property(o object, name string) (dbus.Variant, *dbus.Error) {
	values := map[string]any{
		"Name": o.name, "Description": "", "Parent": o.parent, "ChildCount": int32(len(o.children)), "Locale": "en", "AccessibleId": "", "HelpText": "", // #nosec G115 -- one screen
		"ToolkitName": "Sandi", "Version": "", "ToolkitVersion": "", "AtspiVersion": "2.1", "NActions": int32(1),
	}
	if name == "Id" {
		t.mu.Lock()
		defer t.mu.Unlock()
		return dbus.MakeVariant(t.id), nil
	}
	v, ok := values[name]
	if !ok {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return dbus.MakeVariant(v), nil
}

// export answers the calls that screen readers make. Calls outside this list get D-Bus's own "unknown method".
func (t *Tree) export() error {
	none := ref{"", "/org/a11y/atspi/null"}
	tables := map[string]map[string]any{
		ifaceAccess: {
			"GetChildAtIndex": func(m dbus.Message, i int32) (ref, *dbus.Error) {
				o, err := t.find(m)
				if err != nil || i < 0 || int(i) >= len(o.children) {
					return none, err
				}
				return o.children[i], nil
			},
			"GetChildren": func(m dbus.Message) ([]ref, *dbus.Error) { o, err := t.find(m); return o.children, err },
			"GetIndexInParent": func(m dbus.Message) (int32, *dbus.Error) {
				o, err := t.find(m)
				return o.index, err
			},
			"GetRole":              func(m dbus.Message) (uint32, *dbus.Error) { o, err := t.find(m); return o.role, err },
			"GetRoleName":          func(m dbus.Message) (string, *dbus.Error) { o, err := t.find(m); return o.roleName, err },
			"GetLocalizedRoleName": func(m dbus.Message) (string, *dbus.Error) { o, err := t.find(m); return o.roleName, err },
			"GetState": func(m dbus.Message) ([]uint32, *dbus.Error) {
				o, err := t.find(m)
				bits := make([]uint32, 2)
				for _, s := range o.states {
					bits[s/32] |= 1 << (s % 32)
				}
				return bits, err
			},
			"GetAttributes": func(m dbus.Message) (map[string]string, *dbus.Error) {
				_, err := t.find(m)
				return map[string]string{"toolkit": "Sandi"}, err
			},
			"GetRelationSet": func(m dbus.Message) ([]struct {
				Kind    uint32
				Targets []ref
			}, *dbus.Error) {
				_, err := t.find(m)
				return nil, err
			},
			"GetApplication": func(dbus.Message) (ref, *dbus.Error) { return t.ref(rootPath), nil },
			"GetInterfaces":  func(m dbus.Message) ([]string, *dbus.Error) { o, err := t.find(m); return o.ifaces, err },
		},
		ifaceApp: {
			"GetLocale": func(uint32) (string, *dbus.Error) { return "en", nil },
		},
		ifaceComp: {
			"GetExtents": func(m dbus.Message, _ uint32) (struct{ X, Y, W, H int32 }, *dbus.Error) {
				o, err := t.find(m)
				return struct{ X, Y, W, H int32 }{o.node.X, o.node.Y, o.node.W, o.node.H}, err
			},
			"GetPosition": func(m dbus.Message, _ uint32) (int32, int32, *dbus.Error) {
				o, err := t.find(m)
				return o.node.X, o.node.Y, err
			},
			"GetSize":  func(m dbus.Message) (int32, int32, *dbus.Error) { o, err := t.find(m); return o.node.W, o.node.H, err },
			"GetLayer": func(dbus.Message) (uint32, *dbus.Error) { return 3, nil },
			"Contains": func(m dbus.Message, x, y int32, _ uint32) (bool, *dbus.Error) {
				o, err := t.find(m)
				return x >= o.node.X && y >= o.node.Y && x < o.node.X+o.node.W && y < o.node.Y+o.node.H, err
			},
			"GetAccessibleAtPoint": func(_ dbus.Message, x, y int32, _ uint32) (ref, *dbus.Error) {
				t.mu.Lock()
				defer t.mu.Unlock()
				for _, n := range slices.Backward(t.nodes) {
					if x >= n.X && y >= n.Y && x < n.X+n.W && y < n.Y+n.H {
						return t.ref(path(n.ID)), nil
					}
				}
				return none, nil
			},
		},
		ifaceAction: {
			"GetName":          func(dbus.Message, int32) (string, *dbus.Error) { return "press", nil },
			"GetLocalizedName": func(dbus.Message, int32) (string, *dbus.Error) { return "press", nil },
			"GetDescription":   func(dbus.Message, int32) (string, *dbus.Error) { return "", nil },
			"GetKeyBinding":    func(dbus.Message, int32) (string, *dbus.Error) { return "", nil },
			"GetActions": func(dbus.Message) ([]struct{ Name, Description, Key string }, *dbus.Error) {
				return []struct{ Name, Description, Key string }{{Name: "press"}}, nil
			},
			"DoAction": func(m dbus.Message, i int32) (bool, *dbus.Error) {
				o, err := t.find(m)
				if err != nil || i != 0 || o.node.ID == 0 {
					return false, err
				}
				t.press(o.node.ID)
				return true, nil
			},
		},
		ifaceProps: {
			"Get": func(m dbus.Message, _, name string) (dbus.Variant, *dbus.Error) {
				o, err := t.find(m)
				if err != nil {
					return dbus.Variant{}, err
				}
				return t.property(o, name)
			},
			"GetAll": func(m dbus.Message, iface string) (map[string]dbus.Variant, *dbus.Error) {
				o, err := t.find(m)
				if err != nil {
					return nil, err
				}
				out := map[string]dbus.Variant{}
				for _, name := range map[string][]string{
					ifaceAccess: {"Name", "Description", "Parent", "ChildCount", "Locale", "AccessibleId", "HelpText"},
					ifaceApp:    {"ToolkitName", "Version", "ToolkitVersion", "AtspiVersion", "Id"},
					ifaceAction: {"NActions"},
				}[iface] {
					out[name], _ = t.property(o, name)
				}
				return out, nil
			},
			// The registry gives the application its number this way.
			"Set": func(_ dbus.Message, _, name string, v dbus.Variant) *dbus.Error {
				id, ok := v.Value().(int32)
				if name != "Id" || !ok {
					return dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", nil)
				}
				t.mu.Lock()
				defer t.mu.Unlock()
				t.id = id
				return nil
			},
		},
	}
	for iface, methods := range tables {
		if err := t.conn.ExportSubtreeMethodTable(methods, "/org/a11y/atspi/accessible", iface); err != nil {
			return err
		}
	}
	// Tools ask for a list of all objects at once, and look each one up when it is empty.
	return t.conn.ExportMethodTable(map[string]any{
		"GetItems": func() ([]struct {
			Object, App, Parent ref
			Index, Children     int32
			Interfaces          []string
			Name                string
			Role                uint32
			Description         string
			States              []uint32
		}, *dbus.Error) {
			return nil, nil
		},
	}, cachePath, "org.a11y.atspi.Cache")
}
