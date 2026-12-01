package contact

import "slices"

// Type is what kind of Contact it is, told from the API's isMe, isGroup and
// isBroadcast flags. It is also the value of the list's type filter.
type Type string

// The Contact types.
const (
	TypeIndividual Type = "individual"
	TypeGroup      Type = "group"
	TypeBroadcast  Type = "broadcast"
	TypeSelf       Type = "self"
)

// ValidTypes lists every Type, in the order help prints them.
func ValidTypes() []Type { return []Type{TypeIndividual, TypeGroup, TypeBroadcast, TypeSelf} }

// IsValid reports whether t is a known Type.
func (t Type) IsValid() bool { return slices.Contains(ValidTypes(), t) }

// Status is a Contact's presence.
type Status string

// The Contact statuses.
const (
	StatusOnline  Status = "online"
	StatusOffline Status = "offline"
	StatusAbsent  Status = "absent"
)

// ValidStatuses lists every Status.
func ValidStatuses() []Status { return []Status{StatusOnline, StatusOffline, StatusAbsent} }

// IsValid reports whether s is a known Status.
func (s Status) IsValid() bool { return slices.Contains(ValidStatuses(), s) }

var statusFromWire = map[string]Status{
	"online":  StatusOnline,
	"offline": StatusOffline,
	"absent":  StatusAbsent,
}

// Origin is how a Contact came into the Account.
type Origin string

// The Contact origins.
const (
	OriginAPI      Origin = "api"
	OriginApp      Origin = "app"
	OriginCampaign Origin = "campaign"
	OriginDriver   Origin = "driver"
	OriginImport   Origin = "import"
	OriginWeb      Origin = "web"
)

// ValidOrigins lists every Origin.
func ValidOrigins() []Origin {
	return []Origin{OriginAPI, OriginApp, OriginCampaign, OriginDriver, OriginImport, OriginWeb}
}

// IsValid reports whether o is a known Origin.
func (o Origin) IsValid() bool { return slices.Contains(ValidOrigins(), o) }

var originFromWire = map[string]Origin{
	"api":      OriginAPI,
	"app":      OriginApp,
	"campaign": OriginCampaign,
	"driver":   OriginDriver,
	"import":   OriginImport,
	"web":      OriginWeb,
}

// BlockLevel is how a Contact's block was set: by a block list or by hand.
type BlockLevel string

// The block levels.
const (
	BlockLevelListUnblocked     BlockLevel = "list_unblocked"
	BlockLevelListBlocked       BlockLevel = "list_blocked"
	BlockLevelManuallyUnblocked BlockLevel = "manually_unblocked"
	BlockLevelManuallyBlocked   BlockLevel = "manually_blocked"
)

// ValidBlockLevels lists every BlockLevel.
func ValidBlockLevels() []BlockLevel {
	return []BlockLevel{BlockLevelListUnblocked, BlockLevelListBlocked, BlockLevelManuallyUnblocked, BlockLevelManuallyBlocked}
}

// IsValid reports whether l is a known BlockLevel.
func (l BlockLevel) IsValid() bool { return slices.Contains(ValidBlockLevels(), l) }

// blockLevelFromWire maps the API's numeric codes.
var blockLevelFromWire = map[string]BlockLevel{
	"0": BlockLevelListUnblocked,
	"1": BlockLevelListBlocked,
	"2": BlockLevelManuallyUnblocked,
	"3": BlockLevelManuallyBlocked,
}

// CustomFieldType is the kind of value a custom field holds.
type CustomFieldType string

// The custom field types.
const (
	CustomFieldTypeCPF        CustomFieldType = "cpf"
	CustomFieldTypeCNPJ       CustomFieldType = "cnpj"
	CustomFieldTypeEmail      CustomFieldType = "email"
	CustomFieldTypeDate       CustomFieldType = "date"
	CustomFieldTypeDateRange  CustomFieldType = "date_range"
	CustomFieldTypeHour       CustomFieldType = "hour"
	CustomFieldTypeHourRange  CustomFieldType = "hour_range"
	CustomFieldTypeType       CustomFieldType = "type"
	CustomFieldTypeText       CustomFieldType = "text"
	CustomFieldTypeLongText   CustomFieldType = "long_text"
	CustomFieldTypeNumeric    CustomFieldType = "numeric"
	CustomFieldTypeMonetary   CustomFieldType = "monetary"
	CustomFieldTypePhone      CustomFieldType = "phone"
	CustomFieldTypePostalCode CustomFieldType = "postal_code"
	CustomFieldTypeCheckbox   CustomFieldType = "checkbox"
	CustomFieldTypeList       CustomFieldType = "list"
)

// ValidCustomFieldTypes lists every CustomFieldType.
func ValidCustomFieldTypes() []CustomFieldType {
	return []CustomFieldType{
		CustomFieldTypeCPF, CustomFieldTypeCNPJ, CustomFieldTypeEmail, CustomFieldTypeDate, CustomFieldTypeDateRange,
		CustomFieldTypeHour, CustomFieldTypeHourRange, CustomFieldTypeType, CustomFieldTypeText, CustomFieldTypeLongText,
		CustomFieldTypeNumeric, CustomFieldTypeMonetary, CustomFieldTypePhone, CustomFieldTypePostalCode,
		CustomFieldTypeCheckbox, CustomFieldTypeList,
	}
}

// IsValid reports whether t is a known CustomFieldType.
func (t CustomFieldType) IsValid() bool { return slices.Contains(ValidCustomFieldTypes(), t) }

var customFieldTypeFromWire = map[string]CustomFieldType{
	"cpf":         CustomFieldTypeCPF,
	"cnpj":        CustomFieldTypeCNPJ,
	"email":       CustomFieldTypeEmail,
	"date":        CustomFieldTypeDate,
	"date-range":  CustomFieldTypeDateRange,
	"hour":        CustomFieldTypeHour,
	"hour-range":  CustomFieldTypeHourRange,
	"type":        CustomFieldTypeType,
	"text":        CustomFieldTypeText,
	"long-text":   CustomFieldTypeLongText,
	"numeric":     CustomFieldTypeNumeric,
	"monetary":    CustomFieldTypeMonetary,
	"phone":       CustomFieldTypePhone,
	"postal-code": CustomFieldTypePostalCode,
	"checkbox":    CustomFieldTypeCheckbox,
	"list":        CustomFieldTypeList,
}
