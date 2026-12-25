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
	probeTimeout    = 30 * time.Second
	nameProbeDelay  = 400 * time.Millisecond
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
	hoverQuickAction
	hoverQuickAdd
	hoverSearchBar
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
	setFieldAria2Split
	setFieldAria2MaxConn
	setFieldGlobalDL
	setFieldGlobalUL
	setFieldUserAgent
	setFieldProxyURL
	setFieldYtDlpUseAria2
	setFieldYtDlpAudioFormat
	setFieldYtDlpSubtitles
	setFieldYtDlpCookies
	setFieldTheme
	setFieldExternalRPCURL
	setFieldExternalRPCSecret
	setFieldAdvanced
	settingsFieldCount
)

type Model struct {
	svc             app.Service
	subCh           <-chan struct{}
	snap            app.Snapshot
	themeName       string
	styles          styleSet
	width           int
	height          int
	tab             tabID
	urlActive       bool
	quickURLInput   textinput.Model
	quickBatchInput string
	searchActive    bool
	searchInput     textinput.Model
	selected        int
	tableOffset     int
	inspectorOpen   bool
	collapsed       map[string]bool
	logScroll       int
	helpScroll      int
	modal           modalKind
	add             addFormState
	formats         formatPickerState
	settings        settingsFormState
	del             deleteModalState
	palette         paletteState
	toast           toastState
	hover           hoverTarget
	sortCol         sortColumn
	sortDesc        bool
	spinnerIdx      int
	spinnerActive   bool
	spinnerGen      uint64
}

var (
	engineCycle = []core.Engine{core.EngineAuto, core.EngineAria2, core.EngineYtDlp}
	presetCycle = []core.MediaPreset{
		core.PresetBest,
		core.Preset2160p,
		core.Preset1440p,
		core.Preset1080p,
		core.Preset720p,
		core.Preset480p,
		core.Preset360p,
		core.Preset240p,
		core.Preset144p,
		core.PresetAudio,
		core.PresetCustom,
	}
)
