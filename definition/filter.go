package definition

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"github.com/helix-bedrock/entity/jsonkey"
)

// Subject is who a filter test or a trigger looks at (BDS's FilterSubject).
type Subject uint8

// The subjects, by BDS number.
const (
	SubjectSelf Subject = iota
	SubjectOther
	SubjectPlayer
	SubjectTarget
	SubjectParent
	SubjectBaby
	SubjectBlock
	SubjectDamager
	SubjectHolder
	SubjectItem
)

// subjectNames returns the subjects' JSON names in BDS order.
func subjectNames() []string {
	return []string{"self", "other", "player", "target", "parent", "baby", "block", "damager", "holder", "item"}
}

// String returns the subject's JSON name.
func (s Subject) String() string {
	if names := subjectNames(); int(s) < len(names) {
		return names[s]
	}
	return fmt.Sprintf("subject(%d)", s)
}

func parseSubject(name string) (Subject, bool) {
	i := slices.Index(subjectNames(), name)
	if i < 0 {
		return SubjectSelf, false
	}
	return Subject(i), true
}

// Operator is a filter test's comparison (BDS's FilterOperator).
type Operator uint8

// The operators, by BDS number.
const (
	OpEquals Operator = iota
	OpNotEquals
	OpGreater
	OpLess
	OpGreaterOrEqual
	OpLessOrEqual
)

// operatorNames are the presets of the operator parameter.
var operatorNames = map[string]Operator{
	"=": OpEquals, "==": OpEquals, "equals": OpEquals,
	"not": OpNotEquals, "!=": OpNotEquals, "<>": OpNotEquals,
	">": OpGreater, "<": OpLess, ">=": OpGreaterOrEqual, "<=": OpLessOrEqual,
}

// ParseOperator reads the preset strings of BDS's operator parameter.
func ParseOperator(s string) (Operator, bool) {
	op, ok := operatorNames[s]
	return op, ok
}

// Compare applies the operator to a test's value a and the JSON value b, as
// BDS does for numbers. An unknown operator is false.
func Compare[T int32 | float32](op Operator, a, b T) bool {
	switch op {
	case OpEquals:
		return a == b
	case OpNotEquals:
		return a != b
	case OpGreater:
		return a > b
	case OpLess:
		return a < b
	case OpGreaterOrEqual:
		return a >= b
	case OpLessOrEqual:
		return a <= b
	}
	return false
}

// CompareBool is Compare for bools, ordering false before true.
func CompareBool(op Operator, a, b bool) bool {
	switch op {
	case OpEquals:
		return a == b
	case OpNotEquals:
		return a != b
	case OpGreater:
		return a && !b
	case OpLess:
		return !a && b
	case OpGreaterOrEqual:
		return a || !b
	case OpLessOrEqual:
		return !a || b
	}
	return false
}

// Collection is how a filter group joins its members.
type Collection uint8

// The collections, by BDS number.
const (
	// All passes when every member passes (all_of, all, AND).
	All Collection = iota
	// Any passes when a member passes (any_of, any, OR).
	Any
	// None passes when no member passes (none_of, NOT).
	None
)

// Test is one filter test as written in the JSON. Its meaning is the
// engine's: entity only parses it and joins the results.
type Test struct {
	// Name is the "test" member, such as is_family.
	Name     string
	Subject  Subject
	Operator Operator
	// Domain and Value are the raw JSON members, nil when absent; the test
	// applies its own defaults.
	Domain, Value json.RawMessage

	// text, domain, num and flag are Value and Domain read once by the
	// parser, as mobs run tests every tick; read is set with them.
	text, domain string
	num          float32
	flag, read   bool
	// domainNum is Domain as a number, when numbered is set.
	domainNum int
	numbered  bool
}

// Text is the value as a string, empty when it is none.
func (t *Test) Text() string {
	if t.read {
		return t.text
	}
	return rawText(t.Value)
}

// DomainText is the domain as a string, empty when it is none.
func (t *Test) DomainText() string {
	if t.read {
		return t.domain
	}
	return rawText(t.Domain)
}

// DomainNumber is the domain as a whole number, false when it is none.
func (t *Test) DomainNumber() (int, bool) {
	if t.read {
		return t.domainNum, t.numbered
	}
	return rawInt(t.Domain)
}

// Float is the value as a number, 0 when it is none.
func (t *Test) Float() float32 {
	if t.read {
		return t.num
	}
	return rawNumber(t.Value)
}

// Bool is the value as a bool, true when it is none.
func (t *Test) Bool() bool {
	if t.read {
		return t.flag
	}
	return rawFlag(t.Value)
}

// readValues fills what Text, DomainText, DomainNumber, Float and Bool return.
func (t *Test) readValues() {
	t.text, t.domain, t.num, t.flag = rawText(t.Value), rawText(t.Domain), rawNumber(t.Value), rawFlag(t.Value)
	t.domainNum, t.numbered = rawInt(t.Domain)
	t.read = true
}

func rawText(raw json.RawMessage) string {
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

func rawInt(raw json.RawMessage) (int, bool) {
	var n int
	ok := raw != nil && json.Unmarshal(raw, &n) == nil
	return n, ok
}

func rawNumber(raw json.RawMessage) float32 {
	var f float32
	_ = json.Unmarshal(raw, &f)
	return f
}

func rawFlag(raw json.RawMessage) bool {
	var b bool
	return raw == nil || json.Unmarshal(raw, &b) != nil || b
}

// Tester runs filter tests for one event or check: it knows the actors and
// block each subject names. The engine implements it.
type Tester interface {
	// Test runs t. resolved is false when t's subject is missing, which
	// fails the test whatever the collection.
	Test(t *Test) (pass, resolved bool)
}

// Filter is a filter group (BDS's FilterGroup): its subgroups, then its
// tests. A nil Filter passes.
type Filter struct {
	Collection Collection
	Groups     []*Filter
	Tests      []Test
}

// Eval runs the filter the way BDS does: subgroups first,
// then tests, stopping at the first member that decides the result.
func (f *Filter) Eval(t Tester) bool {
	if f == nil {
		return true
	}
	switch f.Collection {
	case All:
		for _, g := range f.Groups {
			if !g.Eval(t) {
				return false
			}
		}
		for i := range f.Tests {
			if pass, ok := t.Test(&f.Tests[i]); !ok || !pass {
				return false
			}
		}
		return true
	case Any:
		for _, g := range f.Groups {
			if g.Eval(t) {
				return true
			}
		}
		for i := range f.Tests {
			if pass, ok := t.Test(&f.Tests[i]); ok && pass {
				return true
			}
		}
		return false
	case None:
		for _, g := range f.Groups {
			if g.Eval(t) {
				return false
			}
		}
		for i := range f.Tests {
			if pass, ok := t.Test(&f.Tests[i]); ok && pass {
				return false
			}
		}
	}
	return true
}

// ParseFilter reads a filter group as found in a component, such as a
// goal's "filters" member. The group read before an error is returned with
// it. A text read before gives the same group and error again: mobs read
// their components again each time a group changes, and a group is never
// changed after it is read, so the caller must not change it either. The
// parser's fields must not change once it has read a filter.
func (p *Parser) ParseFilter(raw json.RawMessage) (*Filter, error) {
	if r, ok := p.filters.load(raw); ok {
		return r.f, r.err
	}
	f, err := p.parseFilter(raw)
	r := p.filters.store(raw, parsedFilter{f: f, err: err})
	return r.f, r.err
}

// parsedFilter is what ParseFilter read from one text.
type parsedFilter struct {
	f   *Filter
	err error
}

// filterMemo is ParseFilter's record of the filters read, by their text. The
// texts are the components of the definitions a parser read, so it stays as
// small as they are. Mobs read filters on many goroutines at once.
type filterMemo struct {
	mu   sync.RWMutex
	read map[string]parsedFilter
}

// load is the filter read from raw before, if it was.
func (m *filterMemo) load(raw json.RawMessage) (parsedFilter, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.read[string(raw)]
	return r, ok
}

// store keeps r as what raw reads as, unless another goroutine kept one
// first: that one is returned, so every caller gets the same group.
func (m *filterMemo) store(raw json.RawMessage, r parsedFilter) parsedFilter {
	m.mu.Lock()
	defer m.mu.Unlock()
	if had, ok := m.read[string(raw)]; ok {
		return had
	}
	if m.read == nil {
		m.read = map[string]parsedFilter{}
	}
	m.read[string(raw)] = r
	return r
}

// parseFilter reads a "filters" member into a new All group. BDS stops at
// the first member that fails to parse and keeps what it read before it, so
// the group is returned with the error.
func (p *Parser) parseFilter(raw json.RawMessage) (*Filter, error) {
	f := &Filter{Collection: All}
	err := p.parseObject(f, raw)
	return f, err
}

// parseObject matches BDS.
func (p *Parser) parseObject(f *Filter, raw json.RawMessage) error {
	switch kindOf(raw) {
	case kindArray:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return fmt.Errorf("filter: %w", err)
		}
		for _, it := range items {
			if err := p.parseObject(f, it); err != nil {
				return err
			}
		}
		return nil
	case kindObject:
	case kindNull:
		return fmt.Errorf("filter: null member")
	default:
		// Strings, numbers and bools add nothing and do not fail.
		return nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return fmt.Errorf("filter: %w", err)
	}
	if _, ok := obj[jsonkey.Test]; ok {
		return p.parseTest(f, obj)
	}
	if len(obj) > 1 && f.Collection == Any {
		// Several members inside an any group are joined with all.
		g := &Filter{Collection: All}
		err := p.parseObject(g, raw)
		if err == nil {
			f.Groups = append(f.Groups, g)
		}
		return err
	}
	for _, k := range sortedKeys(obj) {
		if err := p.parseMember(f, k, obj[k]); err != nil {
			return err
		}
	}
	return nil
}

// collectionNames are the members a filter object joins tests with, old spellings included.
var collectionNames = map[string]Collection{
	jsonkey.AllOf: All, "all": All, "AND": All,
	jsonkey.AnyOf: Any, "any": Any, "OR": Any,
	jsonkey.NoneOf: None, "NOT": None,
}

// parseMember matches BDS.
func (p *Parser) parseMember(f *Filter, key string, raw json.RawMessage) error {
	if kindOf(raw) == kindNull {
		return fmt.Errorf("filter: member %q is null", key)
	}
	c, ok := collectionNames[key]
	if !ok {
		// BDS hands other members to ActorFilterGroup's legacy filters,
		// which entity does not have.
		return fmt.Errorf("filter: unknown member %q", key)
	}
	if f.Collection == c {
		return p.parseObject(f, raw)
	}
	g := &Filter{Collection: c}
	if err := p.parseObject(g, raw); err != nil {
		return err
	}
	f.Groups = append(f.Groups, g)
	return nil
}

// parseTest matches BDS with the inputs every test shares.
func (p *Parser) parseTest(f *Filter, obj map[string]json.RawMessage) error {
	var name string
	if json.Unmarshal(obj[jsonkey.Test], &name) != nil {
		return fmt.Errorf("filter: member 'test' is not a string")
	}
	if p.KnownTest != nil && !p.KnownTest(name) {
		return fmt.Errorf("filter: test not found: %s", name)
	}
	t := Test{Name: name, Domain: obj[jsonkey.Domain], Value: obj[jsonkey.Value]}
	if raw, ok := obj[jsonkey.Subject]; ok {
		var known bool
		var s string
		var n int
		switch {
		case json.Unmarshal(raw, &s) == nil:
			t.Subject, known = parseSubject(s)
		case json.Unmarshal(raw, &n) == nil:
			// Files written back out of BDS (such as helix-data's) hold the
			// enum number.
			t.Subject, known = Subject(n), n >= 0 && n < len(subjectNames())
		default:
			return fmt.Errorf("filter: test %s: subject is not a string", name)
		}
		if !known {
			return fmt.Errorf("filter: test %s: unknown subject %s", name, raw)
		}
	}
	if raw, ok := obj[jsonkey.Operator]; ok {
		var known bool
		var s string
		var n int
		switch {
		case json.Unmarshal(raw, &s) == nil:
			t.Operator, known = ParseOperator(s)
		case json.Unmarshal(raw, &n) == nil:
			t.Operator, known = Operator(n), n >= 0 && n <= int(OpLessOrEqual)
		default:
			return fmt.Errorf("filter: test %s: operator is not a string", name)
		}
		if !known {
			return fmt.Errorf("filter: test %s: unknown operator %s", name, raw)
		}
	}
	t.readValues()
	f.Tests = append(f.Tests, t)
	return nil
}
