package wsdlgo

import (
	"strconv"

	"github.com/fiorix/wsdl2go/wsdl"
)

// cacheAnonymousTypes gives element-local complex types stable Go names.
// The type name is internal to Go. The containing field retains the XML element name.
func (ge *goEncoder) cacheAnonymousTypes(d *wsdl.Definitions) {
	ge.anonymousTypes = make(map[*wsdl.Element]string)
	used := make(map[string]bool)
	for name := range ge.stypes {
		used[goSymbol(name)] = true
	}
	for name := range ge.ctypes {
		used[goSymbol(name)] = true
	}
	for _, message := range d.Messages {
		used[ge.sanitizedOperationsType(message.Name)] = true
	}

	// Snapshot the root names before adding types to the cache.
	for _, name := range ge.sortedComplexTypes() {
		ge.cacheAnonymousChildren(ge.ctypes[name], goSymbol(name), used)
	}
}

func (ge *goEncoder) cacheAnonymousChildren(parent *wsdl.ComplexType, prefix string, used map[string]bool) {
	registerElements := func(elements []*wsdl.Element) {
		for _, element := range elements {
			ct := element.ComplexType
			if ct == nil || element.Type != "" || element.Ref != "" || ge.anonymousTypes[element] != "" {
				continue
			}
			// Leave wildcard-only wrappers on the existing wildcard code path.
			if len(ct.Attributes) == 0 && ct.SimpleContent == nil && ct.ComplexContent == nil &&
				len(ct.AllElements) == 0 &&
				((ct.Sequence != nil && len(ct.Sequence.Elements) == 0 && len(ct.Sequence.Choices) == 0 && len(ct.Sequence.Any) == 1) ||
					(ct.Choice != nil && len(ct.Choice.Elements) == 0 && len(ct.Choice.Any) == 1)) {
				continue
			}

			base := prefix + goSymbol(element.Name)
			name := base
			for i := 2; used[name]; i++ {
				name = base + strconv.Itoa(i)
			}
			used[name] = true
			ge.anonymousTypes[element] = name
			named := *ct
			named.Name = name
			named.TargetNamespace = ""
			ge.ctypes[name] = &named
			ge.cacheAnonymousChildren(&named, name, used)
		}
	}
	registerSequence := func(sequence *wsdl.Sequence) {
		if sequence == nil {
			return
		}
		registerElements(sequence.Elements)
		for _, choice := range sequence.Choices {
			registerElements(choice.Elements)
		}
	}
	registerElements(parent.AllElements)
	registerSequence(parent.Sequence)
	if parent.Choice != nil {
		registerElements(parent.Choice.Elements)
	}
	if parent.ComplexContent != nil && parent.ComplexContent.Extension != nil {
		ext := parent.ComplexContent.Extension
		registerSequence(ext.Sequence)
		if ext.Choice != nil {
			registerElements(ext.Choice.Elements)
		}
	}
}
