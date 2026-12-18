package app

import (
	"github.com/charmbracelet/bubbles/key"

	"github.com/kooler/MiddayCommander/internal/config"
)

// KeyMap defines all global keybindings.
type KeyMap struct {
	Quit            key.Binding
	TogglePanel     key.Binding
	SwapPanels      key.Binding
	SameDir         key.Binding
	Copy            key.Binding
	Move            key.Binding
	Mkdir           key.Binding
	Delete          key.Binding
	Rename          key.Binding
	View            key.Binding
	Edit            key.Binding
	GoTo            key.Binding
	FuzzyFind       key.Binding
	Bookmarks       key.Binding
	Servers         key.Binding
	Help            key.Binding
	ThemePicker     key.Binding
	CmdExec         key.Binding
	Refresh         key.Binding
	Terminal        key.Binding
	ToggleHidden    key.Binding
	QuickView       key.Binding
	SelectGroup     key.Binding
	DeselectGroup   key.Binding
	InvertSelection key.Binding
	CopyPath        key.Binding
	Tabs            key.Binding // opens the tab list dialog
}

// KeyMapFromConfig builds the global keymap from config.
func KeyMapFromConfig(keys config.KeyBindings) KeyMap {
	return KeyMap{
		Quit:            binding(keys.Quit, "quit"),
		TogglePanel:     binding(keys.TogglePanel, "switch panel"),
		SwapPanels:      binding(keys.SwapPanels, "swap panels"),
		SameDir:         binding(keys.SameDir, "same dir"),
		Copy:            binding(keys.Copy, "copy"),
		Move:            binding(keys.Move, "move"),
		Mkdir:           binding(keys.Mkdir, "mkdir"),
		Delete:          binding(keys.Delete, "delete"),
		Rename:          binding(keys.Rename, "rename"),
		View:            binding(keys.View, "view"),
		Edit:            binding(keys.Edit, "edit"),
		GoTo:            binding(keys.GoTo, "go to"),
		FuzzyFind:       binding(keys.FuzzyFind, "find"),
		Bookmarks:       binding(keys.Bookmarks, "bookmarks"),
		Servers:         binding(keys.Servers, "ssh servers"),
		Help:            binding(keys.Help, "help"),
		ThemePicker:     binding(keys.ThemePicker, "themes"),
		CmdExec:         binding(keys.CmdExec, "run cmd"),
		Refresh:         binding(keys.Refresh, "refresh"),
		Terminal:        binding(keys.Terminal, "terminal"),
		ToggleHidden:    binding(keys.ToggleHidden, "toggle hidden"),
		QuickView:       binding(keys.QuickView, "quick view"),
		SelectGroup:     binding(keys.SelectGroup, "select group"),
		DeselectGroup:   binding(keys.DeselectGroup, "deselect group"),
		InvertSelection: binding(keys.InvertSelection, "invert selection"),
		CopyPath:        binding(keys.CopyPath, "copy path"),
		Tabs:            binding(keys.Tabs, "tab list"),
	}
}

func binding(keys config.StringOrList, help string) key.Binding {
	return key.NewBinding(
		key.WithKeys([]string(keys)...),
		key.WithHelp(keys[0], help),
	)
}
