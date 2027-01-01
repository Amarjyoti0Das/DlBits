package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	defaultWidth    = 100
	defaultHeight   = 30
	spinnerInterval = 120 * time.Millisecond
	toastDuration   = 5 * time.Second
	probeTimeout    = 60 * time.Second
	nameProbeDelay  = 180 * time.Millisecond
	speedHistoryCap = 40
)

const (
	inspectorTabOverview = iota
	inspectorTabFiles
	inspectorTabActivity
	inspectorTabCount
)

type focusPane int

const (
	paneTable focusPane = iota
	paneNav
	paneOmnibox
	paneInspector
)

type tabID int

const (
	tabAll tabID = iota
	tabActive
	tabQueued
	tabDone
	tabFailed
)

type modalKind int

const (
	modalNone modalKind = iota
	modalAdd
	modalFormatPicker
	modalSettings
	modalDelete
	modalClear
	modalQuit
	modalHelp
	modalPalette
)

type toastKind int

const (
	toastInfo toastKind = iota
	toastSuccess
	toastError
)

type hoverKind int

const (
	hoverNone hoverKind = iota
	hoverTab
	hoverTabAction
	hoverTableHeader
	hoverTableRow
	hoverInspectorAction
	hoverInspectorTab
	hoverQuickAction
	hoverQuickAdd
	hoverSearchBar
	hoverNavTab
	hoverNavEngine
	hoverNavSettings
	hoverToolbarSort
	hoverToolbarDensity
	hoverToolbarInspector
	hoverToolbarClearFilter
	hoverRowAction
)

type sortColumn int

const (
	sortAdded sortColumn = iota
	sortTitle
	sortProgress
	sortSpeed
	sortSize
)

type hoverTarget struct {
	kind    hoverKind
	tab     tabID
	action  string
	rowIdx  int
	sortCol sortColumn
	inspTab int
	engine  string
}

type toastState struct {
	text string
	kind toastKind
	seq  uint64
}

const (
	addFieldURL = iota
	addFieldDir
	addFieldName
	addFieldPreset
	addFieldFetchFormats
)

const (
	setFieldDownloadDir = iota
	setFieldMaxConcurrent
	setFieldTheme
	setFieldYtDlpUseAria2
	setFieldYtDlpAudioFormat
	setFieldYtDlpVideoFormat
	setFieldYtDlpSubtitles
	setFieldYtDlpCookies
	setFieldAdvanced
	setFieldAria2Split
	setFieldAria2MaxConn
	setFieldGlobalDL
	setFieldGlobalUL
	setFieldUserAgent
	setFieldProxyURL
	setFieldExternalRPCURL
	setFieldExternalRPCSecret
	settingsFieldCount
)

type Model struct {
	svc                 app.Service
	subCh               <-chan struct{}
	snap                app.Snapshot
	themeName           string
	styles              styleSet
	width               int
	height              int
	tab                 tabID
	urlActive           bool
	quickURLInput       textinput.Model
	quickBatchInput     string
	searchActive        bool
	searchInput         textinput.Model
	selected            int
	multiSelected       map[string]bool
	speedHistory        []int64
	itemSpeedHistory    map[string][]int64
	engineFilter        string
	denseRows           bool
	tableOffset         int
	focusPane           focusPane
	inspectorOpen       bool
	inspectorTab        int
	logScroll           int
	helpScroll          int
	modal               modalKind
	add                 addFormState
	formats             formatPickerState
	settings            settingsFormState
	del                 deleteModalState
	palette             paletteState
	toast               toastState
	hover               hoverTarget
	sortCol             sortColumn
	sortDesc            bool
	spinnerIdx          int
	spinnerActive       bool
	spinnerGen          uint64
	ytDlpUpdateNotified bool
}

var presetCycle = append(append([]core.MediaPreset(nil), core.MediaPresets...), core.PresetCustom)
