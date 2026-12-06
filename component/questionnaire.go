package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// questionnaireKind distinguishes choice questions (radio options) from
// free-text questions (input field).
type questionnaireKind int

const (
	questionnaireChoice questionnaireKind = iota
	questionnaireText
)

// questionnaireQuestion is one survey entry: identity, caption and options.
type questionnaireQuestion struct {
	id      string
	label   string
	kind    questionnaireKind
	options []string
}

// Questionnaire is a survey form (the kit questionnaire): titled questions
// with radio choices or text inputs, kept answers, and a submit action that
// validates every question before firing OnSubmit. Unanswered questions
// have their label marked with the danger color after a failed submit.
//
// The question controls are retained components (created once when the
// question is added) so text input editing state survives across frames;
// answers live in the Questionnaire map and are mirrored into the controls
// on every build.
type Questionnaire struct {
	title       string
	questions   []questionnaireQuestion
	answers     map[string]string
	invalid     map[string]bool
	inputs      map[string]*Input
	radios      map[string][]*Radio
	onSubmit    func(answers map[string]string, w *gpui.Window)
	submitLabel string

	root *elements.Div
}

// NewQuestionnaire creates an empty questionnaire with the given title.
func NewQuestionnaire(title string) *Questionnaire {
	return &Questionnaire{
		title:       title,
		answers:     map[string]string{},
		invalid:     map[string]bool{},
		inputs:      map[string]*Input{},
		radios:      map[string][]*Radio{},
		submitLabel: "Submit",
	}
}

// AddQuestion appends a single-choice question with the given options.
func (q *Questionnaire) AddQuestion(id, label string, options ...string) *Questionnaire {
	q.questions = append(q.questions, questionnaireQuestion{
		id: id, label: label, kind: questionnaireChoice, options: options,
	})
	radios := make([]*Radio, 0, len(options))
	for _, opt := range options {
		option := opt
		r := NewRadio(option)
		r.OnChange(func(checked bool, w *gpui.Window) {
			if !checked {
				return
			}
			q.answers[id] = option
			q.invalid[id] = false
			w.Refresh()
		})
		radios = append(radios, r)
	}
	q.radios[id] = radios
	return q
}

// AddTextInput appends a free-text question.
func (q *Questionnaire) AddTextInput(id, label string) *Questionnaire {
	q.questions = append(q.questions, questionnaireQuestion{id: id, label: label, kind: questionnaireText})
	in := NewInput().FillWidth()
	in.OnChange(func(v string, w *gpui.Window) {
		q.answers[id] = v
		q.invalid[id] = false
		w.Refresh()
	})
	q.inputs[id] = in
	return q
}

// OnSubmit registers the handler fired with the collected answers when the
// submit button is pressed and every question has an answer.
func (q *Questionnaire) OnSubmit(f func(answers map[string]string, w *gpui.Window)) *Questionnaire {
	q.onSubmit = f
	return q
}

// SubmitLabel replaces the submit button caption (default "Submit").
func (q *Questionnaire) SubmitLabel(s string) *Questionnaire { q.submitLabel = s; return q }

// SetAnswer programmatically answers a question: for choice questions value
// must match one of the options, for text questions it fills the field.
func (q *Questionnaire) SetAnswer(id, value string) *Questionnaire {
	q.answers[id] = value
	q.invalid[id] = false
	if in, ok := q.inputs[id]; ok {
		in.SetText(value)
	}
	return q
}

// Answers returns a copy of the currently collected answers.
func (q *Questionnaire) Answers() map[string]string {
	out := make(map[string]string, len(q.answers))
	for k, v := range q.answers {
		out[k] = v
	}
	return out
}

// ElementID implements gpui.Element.
func (q *Questionnaire) ElementID() gpui.ElementId {
	if q.root == nil {
		return gpui.ElementId{}
	}
	return q.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (q *Questionnaire) RequestLayout(w *gpui.Window) { q.root = mountRoot(q.build(w), w) }

// Prepaint implements gpui.Element.
func (q *Questionnaire) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(q.root, w, bounds)
}

// Paint implements gpui.Element.
func (q *Questionnaire) Paint(w *gpui.Window) { q.root.Paint(w) }

func (q *Questionnaire) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("questionnaire", nil))
	st := root.StyleRef()
	st.Flex()
	st.FlexCol()
	st.W_Full()
	st.SetGap(def(12))
	st.TextColor(t.Foreground)

	if q.title != "" {
		titleRow := elements.NewDiv()
		tst := titleRow.StyleRef()
		tst.H(px(28))
		tst.Flex()
		tst.ItemsCenter()
		titleRow.Child(navKitText(q.title, t.Foreground, 15, 700))
		root.Child(titleRow)
	}

	for _, quest := range q.questions {
		block := elements.NewDiv()
		bst := block.StyleRef()
		bst.Flex()
		bst.FlexCol()
		bst.SetGap(def(4))
		bst.W_Full()

		labelColor := t.Foreground
		if q.invalid[quest.id] {
			labelColor = t.DangerForeground
		}
		labelRow := elements.NewDiv()
		lst := labelRow.StyleRef()
		lst.H(px(24))
		lst.Flex()
		lst.ItemsCenter()
		labelRow.Child(navKitText(quest.label, labelColor, 13, 600))
		block.Child(labelRow)

		switch quest.kind {
		case questionnaireChoice:
			opts := elements.NewDiv()
			ost := opts.StyleRef()
			ost.Flex()
			ost.FlexCol()
			ost.SetGap(def(4))
			for _, r := range q.radios[quest.id] {
				r.SetChecked(q.answers[quest.id] == r.label)
				row := elements.NewDiv()
				rst := row.StyleRef()
				rst.H(px(28))
				rst.Flex()
				rst.ItemsCenter()
				row.Child(r)
				opts.Child(row)
			}
			block.Child(opts)
		case questionnaireText:
			if in := q.inputs[quest.id]; in != nil {
				block.Child(in)
			}
		}
		root.Child(block)
	}

	submit := NewButton(q.submitLabel).Variant(ButtonPrimary)
	submit.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		missing := false
		for _, quest := range q.questions {
			if q.answers[quest.id] == "" {
				q.invalid[quest.id] = true
				missing = true
			} else {
				q.invalid[quest.id] = false
			}
		}
		if missing {
			w.Refresh()
			return
		}
		if q.onSubmit != nil {
			q.onSubmit(q.Answers(), w)
		}
		w.Refresh()
	})
	root.Child(submit)
	return root
}
