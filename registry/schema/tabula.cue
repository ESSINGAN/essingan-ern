// The schema of Tabula's public registry: the shape of each file of registry/.
//
//   cue vet -c registry/schema/tabula.cue registry/<file>.yaml -d '#<File>'
//
// CUE checks each file on its own. The rules that cross files (a type's namespace exists, a prefix belongs to one
// type, a parent is a registered type, an exception still clashes, an attribute set is carried by registered types) are
// checked by registry/tool (TAB-01 to TAB-13).
package tabula

import "list"

#Status:    "active" | "provisional" | "proposed" | "deprecated"
#Namespace: =~"^[a-z][a-z0-9]{1,30}$"
#Type:      =~"^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
#Prefix:    =~"^[a-z]{1,4}$"
#PatternID: "E1" | "E2" | "E3" | "E4" | "E5" | "E6" | "E7" | "E8" | "E9" | "E10" | "E11"
#State:     "PENDING" | "CREATING" | "ACTIVE" | "UPDATING" | "DELETING" | "DELETED" | "FAILED"
#Phase:     =~"^[A-Z][A-Z_]*$"
#TypeRef:   =~"^[a-z][a-z0-9]*/[a-z][a-z0-9-]*$"
#Text:      string & !=""

#Tabula: {
	tabula: {
		version: =~"^[0-9]+\\.[0-9]+\\.[0-9]+$"
		status:  #Status
	}
	partitions: {
		rule: #Text
		values: [...{name: #Text, meaning: #Text, introduced_by: #Text}]
		note?: #Text
	}
	patterns: [...{
		id:             #PatternID
		form:           #Text
		used_for:       #Text
		introduced_by?: #Text
	}]
	shapes: [...{
		name:          #Type
		eri_prefix:    #Prefix
		meaning:       #Text
		introduced_by: #Text
	}]
}

#Namespaces: namespaces: [...{
	name:          #Namespace
	owner:         =~"^[a-z][a-z0-9-]*$"
	planes:        [...("hub" | "spoke")] & [_, ...]
	status:        #Status
	owns:          #Text
	introduced_by: #Text
}]

#ResourceType: {
	namespace: #Namespace
	type:      #Type
	id_form:   "eri" | "eri-as-name" | "name" | "account-id" | "none" | "pending"
	eri_prefix?:      #Prefix
	legacy_prefixes?: [...#Prefix]
	proposed_prefix?: #Prefix
	shape?:           #Type
	patterns: [...#PatternID]
	parent?:   #TypeRef
	attaches?: {from: [...#TypeRef] & [_, ...], to: [...#TypeRef] & [_, ...]}
	lifecycle:     =~"^[a-z][a-z0-9-]*$"
	status:        #Status
	introduced_by: #Text
	example:       string
	known_issue?:  =~"^TAB-F[0-9]{2}: "

	// An ERI needs its prefix; a pending type has none yet.
	if id_form == "eri" || id_form == "eri-as-name" || id_form == "none" {eri_prefix: #Prefix}
	if id_form == "pending" {eri_prefix?: _|_}
	// A sub-resource names its parent.
	if list.Contains(patterns, "E8") {parent: #TypeRef}
}

#ResourceTypes: resource_types: [...#ResourceType]

#Lifecycle: {
	states: ["PENDING", "CREATING", "ACTIVE", "UPDATING", "DELETING", "DELETED", "FAILED"]
	profiles: [...{
		name:          =~"^[a-z][a-z0-9-]*$"
		status:        #Status
		introduced_by: #Text
		phases: [...{phase: #Phase, state: #State, note?: #Text}]
	}]
}

#PrefixExceptions: exceptions: [...{
	prefix:      #Prefix
	types:       [...#TypeRef] & [_, _, ...]
	why:         #Text
	to_settle_by: #Text
}]

#AttributeName: =~"^[a-z][a-z0-9]*(_[a-z0-9]+)*(\\.[a-z][a-z0-9]*(_[a-z0-9]+)*)?$"
#AttributeType: "enum" | "boolean" | "integer" | "code" | "ern" | "list-of-enum" | "object"
#LabelKey:      =~"^[a-z0-9]([-a-z0-9.]*[a-z0-9])?/[a-z0-9]([-a-z0-9_.]*[a-z0-9])?$"

#Attribute: {
	name:        #AttributeName
	type:        #AttributeType
	values?:     [...(=~"^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$" | =~"^[a-z][a-z0-9]*$")] & [_, ...]
	pattern?:    #Text
	required?:   bool
	default?:    #Text
	label?:      #LabelKey
	set_by:      "owner" | "person" | "landing-zone"
	observable?: bool
	note?:       #Text

	// Only an enum lists closed values, and every enum does; a code and an ERN have a pattern.
	if type == "enum" || type == "list-of-enum" {values: _}
	if type != "enum" && type != "list-of-enum" {values?: _|_}
	if type == "code" || type == "ern" {pattern: #Text}
}

#AttributeSets: attribute_sets: [...{
	name:          #Type
	version:       =~"^[0-9]+\\.[0-9]+\\.[0-9]+$"
	status:        #Status
	introduced_by: #Text
	label_domain:  =~"^[a-z0-9]([-a-z0-9.]*[a-z0-9])?/$"
	carried_by:    [...#TypeRef] & [_, ...]
	attributes:    [...#Attribute] & [_, ...]
	retired?: [...{
		name:    #AttributeName
		version: =~"^[0-9]+\\.[0-9]+\\.[0-9]+$"
		fate:    "merged" | "observed" | "dropped"
		into?:   #AttributeName
		why:     #Text
		if fate == "merged" {into: #AttributeName}
	}]
}]
