// Package theme implements the go-gpui-kit theme system: a token struct
// mirroring the kit's Theme (the kit ThemeColor), a Tailwind-style
// palette resolver, JSON theme loading (the kit theme files), and the
// active-theme registry used by components.
package theme

import (
	"sort"
	"strings"

	gc "github.com/FlameInTheDark/go-gpui/color"
)

// Mode selects the appearance family of a theme.
type Mode string

// Appearance modes.
const (
	ModeLight Mode = "light"
	ModeDark  Mode = "dark"
)

// SyntaxStyle is the paint style of one syntax token from a theme's highlight
// block. A zero style means the token inherits the editor foreground.
type SyntaxStyle struct {
	Color     gc.Hsla
	HasColor  bool
	Italic    bool
	Bold      bool
	Underline bool
}

// Theme holds every color token used by the component library. Field names
// mirror the kit ThemeColor tokens (dot-separated names become Go fields).
// Zero-value colors mean "unset"; Resolve fills derived defaults so a
// partially populated theme still renders.
type Theme struct {
	Name string
	Mode Mode

	// Base surfaces.
	Background          gc.Hsla
	Foreground          gc.Hsla
	Border              gc.Hsla
	Ring                gc.Hsla
	Overlay             gc.Hsla
	Caret               gc.Hsla
	DragBorder          gc.Hsla
	WindowBorder        gc.Hsla
	Selection           gc.Hsla
	TitleBarBackground  gc.Hsla
	TitleBarBorder      gc.Hsla
	StatusBarBackground gc.Hsla
	StatusBarBorder     gc.Hsla
	PanelBackground     gc.Hsla
	GroupBoxBackground  gc.Hsla
	GroupBoxForeground  gc.Hsla
	AccordionBackground gc.Hsla

	// Primary / secondary / accent / muted.
	PrimaryBackground   gc.Hsla
	PrimaryForeground   gc.Hsla
	PrimaryHover        gc.Hsla
	PrimaryActive       gc.Hsla
	SecondaryBackground gc.Hsla
	SecondaryForeground gc.Hsla
	SecondaryHover      gc.Hsla
	SecondaryActive     gc.Hsla
	AccentBackground    gc.Hsla
	AccentForeground    gc.Hsla
	MutedBackground     gc.Hsla
	MutedForeground     gc.Hsla

	// Semantic states.
	DangerBackground  gc.Hsla
	DangerForeground  gc.Hsla
	DangerHover       gc.Hsla
	DangerActive      gc.Hsla
	SuccessBackground gc.Hsla
	SuccessForeground gc.Hsla
	SuccessHover      gc.Hsla
	SuccessActive     gc.Hsla
	WarningBackground gc.Hsla
	WarningForeground gc.Hsla
	WarningHover      gc.Hsla
	WarningActive     gc.Hsla
	InfoBackground    gc.Hsla
	InfoForeground    gc.Hsla
	InfoHover         gc.Hsla
	InfoActive        gc.Hsla

	// Button fills. These are separate tokens: a theme can give the
	// default button a gradient or a soft tinted danger button whose text
	// stays red, independently of the danger surface itself.
	ButtonBackground          gc.Hsla
	ButtonForeground          gc.Hsla
	ButtonHover               gc.Hsla
	ButtonActive              gc.Hsla
	ButtonPrimary             gc.Hsla
	ButtonPrimaryForeground   gc.Hsla
	ButtonPrimaryHover        gc.Hsla
	ButtonPrimaryActive       gc.Hsla
	ButtonSecondary           gc.Hsla
	ButtonSecondaryForeground gc.Hsla
	ButtonSecondaryHover      gc.Hsla
	ButtonSecondaryActive     gc.Hsla
	ButtonDanger              gc.Hsla
	ButtonDangerForeground    gc.Hsla
	ButtonDangerHover         gc.Hsla
	ButtonDangerActive        gc.Hsla
	ButtonSuccess             gc.Hsla
	ButtonSuccessForeground   gc.Hsla
	ButtonSuccessHover        gc.Hsla
	ButtonSuccessActive       gc.Hsla
	ButtonWarning             gc.Hsla
	ButtonWarningForeground   gc.Hsla
	ButtonWarningHover        gc.Hsla
	ButtonWarningActive       gc.Hsla
	ButtonInfo                gc.Hsla
	ButtonInfoForeground      gc.Hsla
	ButtonInfoHover           gc.Hsla
	ButtonInfoActive          gc.Hsla

	// Inputs.
	InputBorder gc.Hsla

	// Links.
	Link       gc.Hsla
	LinkHover  gc.Hsla
	LinkActive gc.Hsla

	// Lists.
	ListBackground          gc.Hsla
	ListEvenBackground      gc.Hsla
	ListHeadBackground      gc.Hsla
	ListActiveBackground    gc.Hsla
	ListActiveBorder        gc.Hsla
	ListHoverBackground     gc.Hsla
	ListHighlightForeground gc.Hsla

	// Tables.
	TableBackground       gc.Hsla
	TableEvenBackground   gc.Hsla
	TableHeadBackground   gc.Hsla
	TableHeadForeground   gc.Hsla
	TableFootBackground   gc.Hsla
	TableFootForeground   gc.Hsla
	TableActiveBackground gc.Hsla
	TableActiveBorder     gc.Hsla
	TableHoverBackground  gc.Hsla
	TableRowBorder        gc.Hsla

	// Tabs.
	TabBackground             gc.Hsla
	TabForeground             gc.Hsla
	TabActiveBackground       gc.Hsla
	TabActiveForeground       gc.Hsla
	TabBarBackground          gc.Hsla
	TabBarSegmentedBackground gc.Hsla

	// Popovers and dialogs.
	PopoverBackground gc.Hsla
	PopoverForeground gc.Hsla

	// Scrollbars.
	ScrollbarBackground      gc.Hsla
	ScrollbarThumbBackground gc.Hsla
	ScrollbarThumbHover      gc.Hsla

	// Sidebar.
	SidebarBackground        gc.Hsla
	SidebarForeground        gc.Hsla
	SidebarBorder            gc.Hsla
	SidebarAccentBackground  gc.Hsla
	SidebarAccentForeground  gc.Hsla
	SidebarPrimaryBackground gc.Hsla
	SidebarPrimaryForeground gc.Hsla

	// Controls.
	SwitchBackground               gc.Hsla
	SwitchThumbBackground          gc.Hsla
	SkeletonBackground             gc.Hsla
	ProgressBarBackground          gc.Hsla
	SliderBarBackground            gc.Hsla
	SliderThumbBackground          gc.Hsla
	DropTargetBackground           gc.Hsla
	DescriptionListLabelBackground gc.Hsla
	DescriptionListLabelForeground gc.Hsla

	// Chart palette.
	Chart1       gc.Hsla
	Chart2       gc.Hsla
	Chart3       gc.Hsla
	Chart4       gc.Hsla
	Chart5       gc.Hsla
	ChartBullish gc.Hsla
	ChartBearish gc.Hsla
	ChartGrid    gc.Hsla

	// Editor surface and syntax highlighting, from the theme's highlight
	// block. Syntax is keyed by the original names ("keyword", "string",
	// "string.escape", "variable.special", ...).
	EditorForeground           gc.Hsla
	EditorBackground           gc.Hsla
	EditorActiveLineBackground gc.Hsla
	EditorLineNumber           gc.Hsla
	EditorActiveLineNumber     gc.Hsla
	EditorInvisible            gc.Hsla
	Syntax                     map[string]SyntaxStyle

	// Base palette (editor-style base tokens).
	Red          gc.Hsla
	RedLight     gc.Hsla
	Green        gc.Hsla
	GreenLight   gc.Hsla
	Yellow       gc.Hsla
	YellowLight  gc.Hsla
	Blue         gc.Hsla
	BlueLight    gc.Hsla
	Magenta      gc.Hsla
	MagentaLight gc.Hsla
	Cyan         gc.Hsla
	CyanLight    gc.Hsla
	Orange       gc.Hsla

	// Radius tokens (logical pixels, rems-derived).
	Radius   float32
	RadiusSm float32
	RadiusMd float32
	RadiusLg float32
	RadiusXl float32

	// FontSizes in logical pixels.
	FontSizeXs   float32
	FontSizeSm   float32
	FontSizeBase float32
	FontSizeLg   float32
	FontSizeXl   float32
}

// Resolve fills unset tokens with sensible derivations from the tokens that
// are set. It is idempotent.
func (t *Theme) Resolve() {
	if t.Background.IsTransparent() && t.Foreground.IsTransparent() {
		// Nothing to derive from; install the built-in light default.
		*t = *Light()
		return
	}
	if t.Foreground.IsTransparent() {
		t.Foreground = invertL(t.Background)
	}
	if t.Border.IsTransparent() {
		t.Border = t.Foreground.Opacity(0.15)
	}
	if t.Ring.IsTransparent() {
		t.Ring = t.Blue
	}
	if t.Caret.IsTransparent() {
		t.Caret = t.Foreground
	}
	if t.Selection.IsTransparent() {
		t.Selection = t.Blue.Opacity(0.35)
	}
	if t.Overlay.IsTransparent() {
		t.Overlay = gc.Black().Opacity(0.15)
	}
	if t.DragBorder.IsTransparent() {
		t.DragBorder = t.Blue
	}
	// Primary
	if t.PrimaryBackground.IsTransparent() {
		t.PrimaryBackground = t.Foreground
	}
	if t.PrimaryForeground.IsTransparent() {
		t.PrimaryForeground = invertL(t.PrimaryBackground)
	}
	if t.PrimaryHover.IsTransparent() {
		t.PrimaryHover = shiftL(t.PrimaryBackground, 0.07)
	}
	if t.PrimaryActive.IsTransparent() {
		t.PrimaryActive = shiftL(t.PrimaryBackground, 0.14)
	}
	// Secondary
	if t.SecondaryBackground.IsTransparent() {
		t.SecondaryBackground = t.Foreground.Opacity(0.1)
	}
	if t.SecondaryForeground.IsTransparent() {
		t.SecondaryForeground = t.Foreground
	}
	if t.SecondaryHover.IsTransparent() {
		t.SecondaryHover = shiftL(t.SecondaryBackground, 0.06)
	}
	if t.SecondaryActive.IsTransparent() {
		t.SecondaryActive = shiftL(t.SecondaryBackground, 0.12)
	}
	// Accent
	if t.AccentBackground.IsTransparent() {
		t.AccentBackground = t.SecondaryBackground
	}
	if t.AccentForeground.IsTransparent() {
		t.AccentForeground = t.Foreground
	}
	// Muted
	if t.MutedBackground.IsTransparent() {
		t.MutedBackground = t.Foreground.Opacity(0.08)
	}
	if t.MutedForeground.IsTransparent() {
		t.MutedForeground = t.Foreground.Opacity(0.55)
	}
	// Semantic
	if t.DangerBackground.IsTransparent() {
		t.DangerBackground = t.Red
	}
	if t.DangerForeground.IsTransparent() {
		t.DangerForeground = gc.White()
	}
	if t.DangerHover.IsTransparent() {
		t.DangerHover = shiftL(t.DangerBackground, 0.07)
	}
	if t.DangerActive.IsTransparent() {
		t.DangerActive = shiftL(t.DangerBackground, 0.14)
	}
	if t.SuccessBackground.IsTransparent() {
		t.SuccessBackground = t.Green
	}
	if t.SuccessForeground.IsTransparent() {
		t.SuccessForeground = gc.White()
	}
	if t.WarningBackground.IsTransparent() {
		t.WarningBackground = t.Yellow
	}
	if t.WarningForeground.IsTransparent() {
		t.WarningForeground = gc.Black()
	}
	if t.InfoBackground.IsTransparent() {
		t.InfoBackground = t.Cyan
	}
	if t.InfoForeground.IsTransparent() {
		t.InfoForeground = gc.White()
	}
	// Hover/active variants of the semantic surfaces (derives them
	// from the base fill; explicit theme tokens win).
	activeDarken := float32(0.1)
	if t.IsDark() {
		activeDarken = 0.2
	}
	if t.SuccessHover.IsTransparent() {
		t.SuccessHover = t.Background.Blend(t.SuccessBackground.Opacity(0.9))
	}
	if t.SuccessActive.IsTransparent() {
		t.SuccessActive = darkenL(t.SuccessBackground, activeDarken)
	}
	if t.WarningHover.IsTransparent() {
		t.WarningHover = t.Background.Blend(t.WarningBackground.Opacity(0.9))
	}
	if t.WarningActive.IsTransparent() {
		t.WarningActive = darkenL(t.WarningBackground, activeDarken)
	}
	if t.InfoHover.IsTransparent() {
		t.InfoHover = t.Background.Blend(t.InfoBackground.Opacity(0.9))
	}
	if t.InfoActive.IsTransparent() {
		t.InfoActive = darkenL(t.InfoBackground, activeDarken)
	}
	// Inputs
	if t.InputBorder.IsTransparent() {
		t.InputBorder = t.Border
	}
	// Button fills mirror the kit's resolved ThemeColor tokens: the default
	// button is the page surface in light mode (with an input-toned fill in
	// dark mode), while danger/success/warning/info use a 20% tint of the
	// semantic color with that color as the label, not the solid surface.
	if t.ButtonBackground.IsTransparent() {
		if t.IsDark() {
			t.ButtonBackground = t.InputBorder.Opacity(0.3)
		} else {
			t.ButtonBackground = t.Background
		}
	}
	if t.ButtonForeground.IsTransparent() {
		t.ButtonForeground = t.Foreground
	}
	if t.ButtonHover.IsTransparent() {
		t.ButtonHover = t.InputBorder.Opacity(0.5)
	}
	if t.ButtonActive.IsTransparent() {
		t.ButtonActive = t.InputBorder.Opacity(0.7)
	}
	if t.ButtonPrimary.IsTransparent() {
		t.ButtonPrimary = t.PrimaryBackground
	}
	if t.ButtonPrimaryForeground.IsTransparent() {
		t.ButtonPrimaryForeground = t.PrimaryForeground
	}
	if t.ButtonPrimaryHover.IsTransparent() {
		t.ButtonPrimaryHover = t.PrimaryHover
	}
	if t.ButtonPrimaryActive.IsTransparent() {
		t.ButtonPrimaryActive = t.PrimaryActive
	}
	if t.ButtonSecondary.IsTransparent() {
		t.ButtonSecondary = t.SecondaryBackground
	}
	if t.ButtonSecondaryForeground.IsTransparent() {
		t.ButtonSecondaryForeground = t.SecondaryForeground
	}
	if t.ButtonSecondaryHover.IsTransparent() {
		t.ButtonSecondaryHover = t.SecondaryHover
	}
	if t.ButtonSecondaryActive.IsTransparent() {
		t.ButtonSecondaryActive = t.SecondaryActive
	}
	if t.ButtonDanger.IsTransparent() {
		t.ButtonDanger = t.DangerBackground.Opacity(0.2)
	}
	if t.ButtonDangerForeground.IsTransparent() {
		t.ButtonDangerForeground = t.DangerBackground
	}
	if t.ButtonDangerHover.IsTransparent() {
		t.ButtonDangerHover = t.DangerBackground.Opacity(0.3)
	}
	if t.ButtonDangerActive.IsTransparent() {
		t.ButtonDangerActive = t.DangerBackground.Opacity(0.4)
	}
	if t.ButtonSuccess.IsTransparent() {
		t.ButtonSuccess = t.SuccessBackground.Opacity(0.2)
	}
	if t.ButtonSuccessForeground.IsTransparent() {
		t.ButtonSuccessForeground = t.SuccessBackground
	}
	if t.ButtonSuccessHover.IsTransparent() {
		t.ButtonSuccessHover = t.SuccessBackground.Opacity(0.3)
	}
	if t.ButtonSuccessActive.IsTransparent() {
		t.ButtonSuccessActive = t.SuccessBackground.Opacity(0.4)
	}
	if t.ButtonWarning.IsTransparent() {
		t.ButtonWarning = t.WarningBackground.Opacity(0.2)
	}
	if t.ButtonWarningForeground.IsTransparent() {
		t.ButtonWarningForeground = t.WarningBackground
	}
	if t.ButtonWarningHover.IsTransparent() {
		t.ButtonWarningHover = t.WarningBackground.Opacity(0.3)
	}
	if t.ButtonWarningActive.IsTransparent() {
		t.ButtonWarningActive = t.WarningBackground.Opacity(0.4)
	}
	if t.ButtonInfo.IsTransparent() {
		t.ButtonInfo = t.InfoBackground.Opacity(0.2)
	}
	if t.ButtonInfoForeground.IsTransparent() {
		t.ButtonInfoForeground = t.InfoBackground
	}
	if t.ButtonInfoHover.IsTransparent() {
		t.ButtonInfoHover = t.InfoBackground.Opacity(0.3)
	}
	if t.ButtonInfoActive.IsTransparent() {
		t.ButtonInfoActive = t.InfoBackground.Opacity(0.4)
	}
	// Links
	if t.Link.IsTransparent() {
		t.Link = t.Blue
	}
	if t.LinkHover.IsTransparent() {
		t.LinkHover = t.Link.Opacity(0.8)
	}
	if t.LinkActive.IsTransparent() {
		t.LinkActive = t.Link
	}
	// Lists
	if t.ListBackground.IsTransparent() {
		t.ListBackground = t.Background
	}
	if t.ListEvenBackground.IsTransparent() {
		t.ListEvenBackground = t.Background
	}
	if t.ListHeadBackground.IsTransparent() {
		t.ListHeadBackground = t.MutedBackground
	}
	if t.ListActiveBackground.IsTransparent() {
		t.ListActiveBackground = t.Blue.Opacity(0.2)
	}
	if t.ListActiveBorder.IsTransparent() {
		t.ListActiveBorder = t.Blue
	}
	if t.ListHoverBackground.IsTransparent() {
		t.ListHoverBackground = t.MutedBackground
	}
	if t.ListHighlightForeground.IsTransparent() {
		t.ListHighlightForeground = t.Blue
	}
	// Tables
	if t.TableBackground.IsTransparent() {
		t.TableBackground = t.ListBackground
	}
	if t.TableEvenBackground.IsTransparent() {
		t.TableEvenBackground = t.ListEvenBackground
	}
	if t.TableHeadBackground.IsTransparent() {
		t.TableHeadBackground = t.ListHeadBackground
	}
	if t.TableHeadForeground.IsTransparent() {
		t.TableHeadForeground = t.MutedForeground
	}
	if t.TableFootBackground.IsTransparent() {
		t.TableFootBackground = t.ListHeadBackground
	}
	if t.TableFootForeground.IsTransparent() {
		t.TableFootForeground = t.MutedForeground
	}
	if t.TableActiveBackground.IsTransparent() {
		t.TableActiveBackground = t.ListActiveBackground
	}
	if t.TableActiveBorder.IsTransparent() {
		t.TableActiveBorder = t.ListActiveBorder
	}
	if t.TableHoverBackground.IsTransparent() {
		t.TableHoverBackground = t.ListHoverBackground
	}
	if t.TableRowBorder.IsTransparent() {
		t.TableRowBorder = t.Border.Opacity(0.7)
	}
	// Tabs
	if t.TabBackground.IsTransparent() {
		t.TabBackground = gc.TransparentBlack()
	}
	if t.TabForeground.IsTransparent() {
		t.TabForeground = t.MutedForeground
	}
	if t.TabActiveBackground.IsTransparent() {
		t.TabActiveBackground = t.Background
	}
	if t.TabActiveForeground.IsTransparent() {
		t.TabActiveForeground = t.Foreground
	}
	if t.TabBarBackground.IsTransparent() {
		t.TabBarBackground = t.Background
	}
	if t.TabBarSegmentedBackground.IsTransparent() {
		t.TabBarSegmentedBackground = t.SecondaryBackground
	}
	// Popover
	if t.PopoverBackground.IsTransparent() {
		t.PopoverBackground = t.Background
	}
	if t.PopoverForeground.IsTransparent() {
		t.PopoverForeground = t.Foreground
	}
	// Scrollbar
	if t.ScrollbarBackground.IsTransparent() {
		t.ScrollbarBackground = gc.TransparentBlack()
	}
	if t.ScrollbarThumbBackground.IsTransparent() {
		t.ScrollbarThumbBackground = t.MutedForeground.Opacity(0.4)
	}
	if t.ScrollbarThumbHover.IsTransparent() {
		t.ScrollbarThumbHover = t.MutedForeground
	}
	// Sidebar
	if t.SidebarBackground.IsTransparent() {
		t.SidebarBackground = t.MutedBackground
	}
	if t.SidebarForeground.IsTransparent() {
		t.SidebarForeground = t.Foreground
	}
	if t.SidebarBorder.IsTransparent() {
		t.SidebarBorder = t.Border
	}
	if t.SidebarAccentBackground.IsTransparent() {
		t.SidebarAccentBackground = shiftL(t.SidebarBackground, 0.05)
	}
	if t.SidebarAccentForeground.IsTransparent() {
		t.SidebarAccentForeground = t.Foreground
	}
	if t.SidebarPrimaryBackground.IsTransparent() {
		t.SidebarPrimaryBackground = t.PrimaryBackground
	}
	if t.SidebarPrimaryForeground.IsTransparent() {
		t.SidebarPrimaryForeground = t.PrimaryForeground
	}
	// Controls
	if t.SwitchBackground.IsTransparent() {
		t.SwitchBackground = t.Foreground.Opacity(0.25)
	}
	if t.SwitchThumbBackground.IsTransparent() {
		t.SwitchThumbBackground = t.Background
	}
	if t.SkeletonBackground.IsTransparent() {
		t.SkeletonBackground = t.SecondaryBackground
	}
	if t.ProgressBarBackground.IsTransparent() {
		t.ProgressBarBackground = t.Foreground
	}
	if t.SliderBarBackground.IsTransparent() {
		t.SliderBarBackground = t.Foreground
	}
	if t.SliderThumbBackground.IsTransparent() {
		t.SliderThumbBackground = t.Background
	}
	if t.DropTargetBackground.IsTransparent() {
		t.DropTargetBackground = t.Blue.Opacity(0.25)
	}
	if t.DescriptionListLabelForeground.IsTransparent() {
		t.DescriptionListLabelForeground = t.MutedForeground
	}
	if t.DescriptionListLabelBackground.IsTransparent() {
		t.DescriptionListLabelBackground = t.Background.Blend(t.Border.Opacity(0.2))
	}
	if t.PanelBackground.IsTransparent() {
		t.PanelBackground = t.Background
	}
	if t.GroupBoxBackground.IsTransparent() {
		// the kit blends the page background with the secondary surface, so a
		// group box is a shade off the window instead of the same tone as the
		// muted controls it contains (skeleton, switch, progress track).
		alpha := float32(0.4)
		if t.IsDark() {
			alpha = 0.3
		}
		t.GroupBoxBackground = t.Background.Blend(t.SecondaryBackground.Opacity(alpha))
	}
	if t.GroupBoxForeground.IsTransparent() {
		t.GroupBoxForeground = t.Foreground
	}
	if t.AccordionBackground.IsTransparent() {
		t.AccordionBackground = t.Background
	}
	if t.TitleBarBackground.IsTransparent() {
		t.TitleBarBackground = t.MutedBackground
	}
	if t.TitleBarBorder.IsTransparent() {
		t.TitleBarBorder = t.Border
	}
	if t.StatusBarBackground.IsTransparent() {
		t.StatusBarBackground = t.MutedBackground
	}
	if t.StatusBarBorder.IsTransparent() {
		t.StatusBarBorder = t.Border
	}
	if t.WindowBorder.IsTransparent() {
		t.WindowBorder = t.Border
	}
	// Charts
	if t.Chart1.IsTransparent() {
		t.Chart1 = t.Blue
	}
	if t.Chart2.IsTransparent() {
		t.Chart2 = t.Cyan
	}
	if t.Chart3.IsTransparent() {
		t.Chart3 = t.Green
	}
	if t.Chart4.IsTransparent() {
		t.Chart4 = t.Yellow
	}
	if t.Chart5.IsTransparent() {
		t.Chart5 = t.Magenta
	}
	if t.ChartBullish.IsTransparent() {
		t.ChartBullish = t.Green
	}
	if t.ChartBearish.IsTransparent() {
		t.ChartBearish = t.Red
	}
	if t.ChartGrid.IsTransparent() {
		t.ChartGrid = t.Border.Opacity(0.6)
	}
	// Base palette fallbacks
	if t.Red.IsTransparent() {
		t.Red = Palette["red-600"]
	}
	if t.RedLight.IsTransparent() {
		t.RedLight = Palette["red-400"]
	}
	if t.Green.IsTransparent() {
		t.Green = Palette["green-600"]
	}
	if t.GreenLight.IsTransparent() {
		t.GreenLight = Palette["green-400"]
	}
	if t.Yellow.IsTransparent() {
		t.Yellow = Palette["yellow-600"]
	}
	if t.YellowLight.IsTransparent() {
		t.YellowLight = Palette["yellow-400"]
	}
	if t.Blue.IsTransparent() {
		t.Blue = Palette["blue-600"]
	}
	if t.BlueLight.IsTransparent() {
		t.BlueLight = Palette["blue-400"]
	}
	if t.Magenta.IsTransparent() {
		t.Magenta = Palette["purple-600"]
	}
	if t.MagentaLight.IsTransparent() {
		t.MagentaLight = Palette["purple-400"]
	}
	if t.Cyan.IsTransparent() {
		t.Cyan = Palette["cyan-600"]
	}
	if t.CyanLight.IsTransparent() {
		t.CyanLight = Palette["cyan-400"]
	}
	if t.Orange.IsTransparent() {
		t.Orange = Palette["orange-600"]
	}
	// Editor surfaces and syntax colors.
	if t.EditorForeground.IsTransparent() {
		t.EditorForeground = t.Foreground
	}
	if t.EditorBackground.IsTransparent() {
		t.EditorBackground = t.Background
	}
	if t.EditorActiveLineBackground.IsTransparent() {
		t.EditorActiveLineBackground = t.MutedBackground
	}
	if t.EditorLineNumber.IsTransparent() {
		t.EditorLineNumber = t.MutedForeground
	}
	if t.EditorActiveLineNumber.IsTransparent() {
		t.EditorActiveLineNumber = t.Foreground
	}
	if t.EditorInvisible.IsTransparent() {
		t.EditorInvisible = t.MutedForeground.Opacity(0.4)
	}
	if t.Syntax == nil {
		t.Syntax = map[string]SyntaxStyle{
			"attribute":             {Color: t.Blue, HasColor: true},
			"boolean":               {Color: t.Magenta, HasColor: true},
			"comment":               {Color: t.MutedForeground, HasColor: true},
			"comment.doc":           {Color: t.MutedForeground, HasColor: true},
			"constant":              {Color: t.Magenta, HasColor: true},
			"constructor":           {Color: t.Blue, HasColor: true},
			"embedded":              {Color: t.Foreground, HasColor: true},
			"function":              {Color: t.Blue, HasColor: true},
			"keyword":               {Color: t.Blue, HasColor: true},
			"link_text":             {Color: t.Blue, HasColor: true},
			"link_uri":              {Color: t.MutedForeground, HasColor: true, Italic: true},
			"number":                {Color: t.Magenta, HasColor: true},
			"string":                {Color: t.Green, HasColor: true},
			"string.escape":         {Color: t.Green, HasColor: true},
			"string.regex":          {Color: t.Green, HasColor: true},
			"string.special":        {Color: t.Red, HasColor: true},
			"string.special.symbol": {Color: t.Red, HasColor: true},
			"tag":                   {Color: t.Blue, HasColor: true},
			"text.literal":          {Color: t.Magenta, HasColor: true},
			"text.code.span":        {Color: t.Magenta, HasColor: true},
			"title":                 {Color: t.Blue, HasColor: true, Bold: true},
			"type":                  {Color: t.Magenta, HasColor: true},
			"property":              {Color: t.Foreground, HasColor: true},
			"variable":              {Color: t.Foreground, HasColor: true},
			"variable.special":      {Color: t.Red, HasColor: true},
		}
	}
	// Radii and font sizes.
	if t.Radius == 0 {
		t.Radius = 6
	}
	if t.RadiusSm == 0 {
		t.RadiusSm = 4
	}
	if t.RadiusMd == 0 {
		t.RadiusMd = 6
	}
	if t.RadiusLg == 0 {
		t.RadiusLg = 8
	}
	if t.RadiusXl == 0 {
		t.RadiusXl = 12
	}
	if t.FontSizeXs == 0 {
		t.FontSizeXs = 12
	}
	if t.FontSizeSm == 0 {
		t.FontSizeSm = 14
	}
	if t.FontSizeBase == 0 {
		t.FontSizeBase = 16
	}
	if t.FontSizeLg == 0 {
		t.FontSizeLg = 18
	}
	if t.FontSizeXl == 0 {
		t.FontSizeXl = 20
	}
}

// IsDark reports whether the theme is the dark mode family.
func (t *Theme) IsDark() bool { return t.Mode == ModeDark }

// SyntaxColor resolves a syntax token name to its color. Dotted names fall
// back through their parents ("string.special.symbol" -> "string.special" ->
// "string") before the editor foreground.
func (t *Theme) SyntaxColor(name string) gc.Hsla {
	if s, ok := t.SyntaxStyleOf(name); ok && s.HasColor {
		return s.Color
	}
	if !t.EditorForeground.IsTransparent() {
		return t.EditorForeground
	}
	return t.Foreground
}

// SyntaxStyleOf returns the first style registered for name or one of its
// dotted parents.
func (t *Theme) SyntaxStyleOf(name string) (SyntaxStyle, bool) {
	for key := name; key != ""; {
		if s, ok := t.Syntax[key]; ok {
			return s, true
		}
		i := strings.LastIndexByte(key, '.')
		if i < 0 {
			break
		}
		key = key[:i]
	}
	return SyntaxStyle{}, false
}

// invertL returns c with inverted lightness (keeps hue/sat).
func invertL(c gc.Hsla) gc.Hsla {
	out := c
	out.L = 1 - c.L
	return out
}

// shiftL nudges lightness by delta, clamped to [0, 1], moving dark surfaces
// lighter and light surfaces darker for hover/active states.
func shiftL(c gc.Hsla, delta float32) gc.Hsla {
	out := c
	if c.L < 0.5 {
		out.L = clamp01(c.L + delta)
	} else {
		out.L = clamp01(c.L - delta)
	}
	return out
}

// darkenL lowers the lightness by delta (Hsla.darken).
func darkenL(c gc.Hsla, delta float32) gc.Hsla {
	out := c
	out.L = clamp01(c.L - delta)
	return out
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// TokenNames lists every supported dotted token key across both the
// the kit default-theme dialect and the editor theme dialect.
func TokenNames() []string {
	fields := tokenFields(&Theme{})
	out := make([]string, 0, len(fields))
	for k := range fields {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// tokenFields maps dotted token names to field pointers for both dialects.
// The editor dialect (themes/*.json) uses title_bar.background; the default
// theme dialect uses title_bar.background too, so most keys are shared.
func tokenFields(t *Theme) map[string]*gc.Hsla {
	return map[string]*gc.Hsla{
		"background":                         &t.Background,
		"foreground":                         &t.Foreground,
		"border":                             &t.Border,
		"ring":                               &t.Ring,
		"overlay":                            &t.Overlay,
		"caret":                              &t.Caret,
		"drag_border":                        &t.DragBorder,
		"window.border":                      &t.WindowBorder,
		"selection.background":               &t.Selection,
		"title_bar.background":               &t.TitleBarBackground,
		"title_bar.border":                   &t.TitleBarBorder,
		"status_bar.background":              &t.StatusBarBackground,
		"status_bar.border":                  &t.StatusBarBorder,
		"panel.background":                   &t.PanelBackground,
		"group_box.background":               &t.GroupBoxBackground,
		"group_box.foreground":               &t.GroupBoxForeground,
		"accordion.background":               &t.AccordionBackground,
		"primary.background":                 &t.PrimaryBackground,
		"primary.foreground":                 &t.PrimaryForeground,
		"primary.hover.background":           &t.PrimaryHover,
		"primary.active.background":          &t.PrimaryActive,
		"secondary.background":               &t.SecondaryBackground,
		"secondary.foreground":               &t.SecondaryForeground,
		"secondary.hover.background":         &t.SecondaryHover,
		"secondary.active.background":        &t.SecondaryActive,
		"accent.background":                  &t.AccentBackground,
		"accent.foreground":                  &t.AccentForeground,
		"muted.background":                   &t.MutedBackground,
		"muted.foreground":                   &t.MutedForeground,
		"danger.background":                  &t.DangerBackground,
		"danger.foreground":                  &t.DangerForeground,
		"danger.hover.background":            &t.DangerHover,
		"danger.active.background":           &t.DangerActive,
		"success.background":                 &t.SuccessBackground,
		"success.foreground":                 &t.SuccessForeground,
		"success.hover.background":           &t.SuccessHover,
		"success.active.background":          &t.SuccessActive,
		"warning.background":                 &t.WarningBackground,
		"warning.foreground":                 &t.WarningForeground,
		"warning.hover.background":           &t.WarningHover,
		"warning.active.background":          &t.WarningActive,
		"info.background":                    &t.InfoBackground,
		"info.foreground":                    &t.InfoForeground,
		"info.hover.background":              &t.InfoHover,
		"info.active.background":             &t.InfoActive,
		"button.background":                  &t.ButtonBackground,
		"button.foreground":                  &t.ButtonForeground,
		"button.hover.background":            &t.ButtonHover,
		"button.active.background":           &t.ButtonActive,
		"button.primary.background":          &t.ButtonPrimary,
		"button.primary.foreground":          &t.ButtonPrimaryForeground,
		"button.primary.hover.background":    &t.ButtonPrimaryHover,
		"button.primary.active.background":   &t.ButtonPrimaryActive,
		"button.secondary.background":        &t.ButtonSecondary,
		"button.secondary.foreground":        &t.ButtonSecondaryForeground,
		"button.secondary.hover.background":  &t.ButtonSecondaryHover,
		"button.secondary.active.background": &t.ButtonSecondaryActive,
		"button.danger.background":           &t.ButtonDanger,
		"button.danger.foreground":           &t.ButtonDangerForeground,
		"button.danger.hover.background":     &t.ButtonDangerHover,
		"button.danger.active.background":    &t.ButtonDangerActive,
		"button.success.background":          &t.ButtonSuccess,
		"button.success.foreground":          &t.ButtonSuccessForeground,
		"button.success.hover.background":    &t.ButtonSuccessHover,
		"button.success.active.background":   &t.ButtonSuccessActive,
		"button.warning.background":          &t.ButtonWarning,
		"button.warning.foreground":          &t.ButtonWarningForeground,
		"button.warning.hover.background":    &t.ButtonWarningHover,
		"button.warning.active.background":   &t.ButtonWarningActive,
		"button.info.background":             &t.ButtonInfo,
		"button.info.foreground":             &t.ButtonInfoForeground,
		"button.info.hover.background":       &t.ButtonInfoHover,
		"button.info.active.background":      &t.ButtonInfoActive,
		"input.border":                       &t.InputBorder,
		"link":                               &t.Link,
		"link.hover":                         &t.LinkHover,
		"link.active":                        &t.LinkActive,
		"link.foreground":                    &t.Link,
		"link.hover.foreground":              &t.LinkHover,
		"link.active.foreground":             &t.LinkActive,
		"list.background":                    &t.ListBackground,
		"list.even.background":               &t.ListEvenBackground,
		"list.head.background":               &t.ListHeadBackground,
		"list.active.background":             &t.ListActiveBackground,
		"list.active.border":                 &t.ListActiveBorder,
		"list.hover.background":              &t.ListHoverBackground,
		"list.highlight.foreground":          &t.ListHighlightForeground,
		"table.background":                   &t.TableBackground,
		"table.even.background":              &t.TableEvenBackground,
		"table.head.background":              &t.TableHeadBackground,
		"table.head.foreground":              &t.TableHeadForeground,
		"table.foot.background":              &t.TableFootBackground,
		"table.foot.foreground":              &t.TableFootForeground,
		"table.active.background":            &t.TableActiveBackground,
		"table.active.border":                &t.TableActiveBorder,
		"table.hover.background":             &t.TableHoverBackground,
		"table.row.border":                   &t.TableRowBorder,
		"tab.background":                     &t.TabBackground,
		"tab.foreground":                     &t.TabForeground,
		"tab.active.background":              &t.TabActiveBackground,
		"tab.active.foreground":              &t.TabActiveForeground,
		"tab_bar.background":                 &t.TabBarBackground,
		"tab_bar.segmented.background":       &t.TabBarSegmentedBackground,
		"popover.background":                 &t.PopoverBackground,
		"popover.foreground":                 &t.PopoverForeground,
		"scrollbar.background":               &t.ScrollbarBackground,
		"scrollbar.thumb.background":         &t.ScrollbarThumbBackground,
		"scrollbar.thumb.hover.background":   &t.ScrollbarThumbHover,
		"sidebar.background":                 &t.SidebarBackground,
		"sidebar.foreground":                 &t.SidebarForeground,
		"sidebar.border":                     &t.SidebarBorder,
		"sidebar.accent.background":          &t.SidebarAccentBackground,
		"sidebar.accent.foreground":          &t.SidebarAccentForeground,
		"sidebar.primary.background":         &t.SidebarPrimaryBackground,
		"sidebar.primary.foreground":         &t.SidebarPrimaryForeground,
		"switch.background":                  &t.SwitchBackground,
		"switch.thumb.background":            &t.SwitchThumbBackground,
		"skeleton.background":                &t.SkeletonBackground,
		"progress_bar.background":            &t.ProgressBarBackground,
		"slider.bar.background":              &t.SliderBarBackground,
		"slider.thumb.background":            &t.SliderThumbBackground,
		"drop_target.background":             &t.DropTargetBackground,
		"description_list.label.background":  &t.DescriptionListLabelBackground,
		"description_list.label.foreground":  &t.DescriptionListLabelForeground,
		"description_list_label.foreground":  &t.DescriptionListLabelForeground,
		"chart.1":                            &t.Chart1,
		"chart.2":                            &t.Chart2,
		"chart.3":                            &t.Chart3,
		"chart.4":                            &t.Chart4,
		"chart.5":                            &t.Chart5,
		"chart.bullish":                      &t.ChartBullish,
		"chart.bearish":                      &t.ChartBearish,
		"chart.grid":                         &t.ChartGrid,
		"base.red":                           &t.Red,
		"base.red.light":                     &t.RedLight,
		"base.green":                         &t.Green,
		"base.green.light":                   &t.GreenLight,
		"base.yellow":                        &t.Yellow,
		"base.yellow.light":                  &t.YellowLight,
		"base.blue":                          &t.Blue,
		"base.blue.light":                    &t.BlueLight,
		"base.magenta":                       &t.Magenta,
		"base.magenta.light":                 &t.MagentaLight,
		"base.cyan":                          &t.Cyan,
		"base.cyan.light":                    &t.CyanLight,
		"base.orange":                        &t.Orange,
		"editor.foreground":                  &t.Foreground,
	}
}

// applyToken sets one dotted token if it is known. Returns whether it was.
func (t *Theme) applyToken(key string, c gc.Hsla) bool {
	key = strings.ToLower(key)
	if p, ok := tokenFields(t)[key]; ok {
		*p = c
		return true
	}
	return false
}
