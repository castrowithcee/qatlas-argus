package tui

import (
	"context"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
)

// dataFields are the fields of the page Data, one per setting of the retention. The ID of a field is the name of
// its setting.
var dataFields = []struct {
	setting     string
	label, hint kit.TextID
}{
	{retention.SettingLogs, textFieldLogDays, textHintLogDays},
	{retention.SettingHistory, textFieldHistoryDays, textHintHistoryDays},
	{retention.SettingCache, textFieldCacheDays, textHintCacheDays},
	{retention.SettingFiles, textFieldFilesMB, textHintFilesMB},
}

// dataText is the value of a setting as it is typed and as the core takes it.
func dataText(i retention.Info, setting string) string {
	switch setting {
	case retention.SettingLogs:
		return strconv.Itoa(i.LogDays)
	case retention.SettingCache:
		return strconv.Itoa(i.CacheDays)
	case retention.SettingFiles:
		return strconv.Itoa(i.FilesMB)
	}
	return strconv.Itoa(i.HistoryDays)
}

// dataSpec is the form of the page Data: the settings of this device, read from its own store, with the default
// beside each value.
func (m *model) dataSpec() (kit.FormSpec, error) {
	info, err := retention.Read(context.Background(), m.store)
	if err != nil {
		return kit.FormSpec{}, err
	}
	std := retention.Info{LogDays: retention.DefaultLogDays, HistoryDays: retention.DefaultHistoryDays, CacheDays: retention.DefaultCacheDays, FilesMB: retention.DefaultFilesMB}
	var fields []kit.FormField
	for _, f := range dataFields {
		fields = append(fields, kit.FormField{ID: kit.FieldID(f.setting), Kind: kit.FieldText, Label: f.label, Hint: f.hint,
			Value:  kit.FormValue{Text: dataText(info, f.setting)},
			Status: kit.FormStatus{Text: m.text.Lookup(textBudgetDefault, dataText(std, f.setting)), Style: kit.StyleHint}})
	}
	return formSpec(textDataLead, fields), nil
}

// saveData writes the periods that were changed, in one step through the core, which refuses a value with its
// own message.
func (m *model) saveData(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	ctx := context.Background()
	info, err := retention.Read(ctx, m.store)
	if err != nil {
		return nil, err
	}
	changes := map[string]string{}
	for _, f := range dataFields {
		if typed := strings.TrimSpace(v[kit.FieldID(f.setting)].Text); typed != dataText(info, f.setting) {
			changes[f.setting] = typed
		}
	}
	if _, err := retention.Set(ctx, m.store, changes); err != nil {
		return nil, err
	}
	m.say(kit.MessageResult, m.text.Lookup(textDataSaved))
	return nil, nil
}

// cleanedMsg ends a clean-up that ran in the background.
type cleanedMsg struct {
	res retention.Result
	err error
}

// pruneKey starts the clean-up at once, unless one is running. It runs in the background, as deleting may take a
// while.
func (m *model) pruneKey() tea.Cmd {
	if m.page() != onData || m.cleaning {
		return nil
	}
	m.cleaning = true
	store := m.store
	return func() tea.Msg {
		res, err := retention.Run(context.Background(), store, time.Now())
		return cleanedMsg{res, err}
	}
}

// cleaned shows what the clean-up removed and how much space it freed; a failure comes after what was done.
func (m *model) cleaned(msg cleanedMsg) {
	m.cleaning = false
	m.usageWanted = true
	d := msg.res.Deleted
	text := m.text.Lookup(textCleaned, d[retention.KindLogs], d[retention.KindRuns], d[retention.KindMirrors],
		d[retention.KindCheckouts], d[retention.KindTemp], d[retention.KindCaches], d[retention.KindFiles], core.FormatBytes(msg.res.Bytes))
	if msg.res.Skipped > 0 {
		text += " " + m.text.Lookup(textCleanedSkipped, msg.res.Skipped)
	}
	kind := kit.MessageResult
	if msg.err != nil {
		kind, text = kit.MessageError, text+" "+msg.err.Error()
	}
	m.say(kind, text)
}
