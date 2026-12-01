package api

// ---- Product families (VAR, docs/rules/variants.md) ----

// FamilyRequest is the family's own fields; Levels only on create.
type FamilyRequest struct {
	Name           string               `json:"name"`
	CategoryID     int64                `json:"categoryId"`
	UnitID         int64                `json:"unitId"`
	TaxRate        string               `json:"taxRate"`
	SupplierID     int64                `json:"supplierId"` // 0 = none
	HasExpiry      bool                 `json:"hasExpiry"`
	TrackSerial    bool                 `json:"trackSerial"`
	WarrantyMonths int                  `json:"warrantyMonths"`
	Picture        string               `json:"picture"` // an uploads/products address or ""
	SellingPrice   string               `json:"sellingPrice"`
	WholesalePrice string               `json:"wholesalePrice"`
	CostPrice      string               `json:"costPrice"` // only pre-fills new variants (VAR-6)
	Barcode        string               `json:"barcode"`
	RepriceStock   bool                 `json:"repriceStock,omitempty" tstype:",optional"`
	Levels         []FamilyLevelRequest `json:"levels,omitempty" tstype:",optional"`
}

// FamilyLevelRequest: the level's shared values, and the parents (by their value
// one level up) with their own.
type FamilyLevelRequest struct {
	Name   string             `json:"name"`
	Values []string           `json:"values"`
	Prices []string           `json:"prices,omitempty" tstype:",optional"` // each value's own selling price, "" = none (VAR-5)
	Whole  []string           `json:"whole,omitempty" tstype:",optional"`  // its wholesale price
	Costs  []string           `json:"costs,omitempty" tstype:",optional"`  // its cost (pre-fills new variants, VAR-6)
	Own    []FamilyOwnRequest `json:"own,omitempty" tstype:",optional"`
}

type FamilyOwnRequest struct {
	Parent string   `json:"parent"`
	Skip   []string `json:"skip,omitempty" tstype:",optional"` // shared values it leaves out (VAR-2)
	Values []string `json:"values"`
	Prices []string `json:"prices,omitempty" tstype:",optional"`
	Whole  []string `json:"whole,omitempty" tstype:",optional"`
	Costs  []string `json:"costs,omitempty" tstype:",optional"`
}

type FamilyLevelAdd struct {
	Name  string `json:"name"`
	Value string `json:"value"` // what the variants there are now take (VAR-10)
}

// FamilyValuesRequest saves one set: a level's shared values (parentId 0) or one parent's own.
type FamilyValuesRequest struct {
	ParentID int64             `json:"parentId"`
	Values   []FamilyValueEdit `json:"values"`
}

type FamilyValueEdit struct {
	ID    int64  `json:"id"` // 0 = new
	Text  string `json:"text"`
	Price string `json:"price"` // its own selling price, "" = none (VAR-5)
	Whole string `json:"whole"`
	Cost  string `json:"cost"`
}

// FamilyGroupRequest is Make a family from existing products (VAR-14).
type FamilyGroupRequest struct {
	Family     FamilyRequest         `json:"family"`
	LevelNames []string              `json:"levelNames"`
	Members    []FamilyMemberRequest `json:"members"`
}

type FamilyMemberRequest struct {
	ProductID int64    `json:"productId"`
	Values    []string `json:"values"`
}

type FamilyPreview struct {
	Members []FamilyMemberChange `json:"members"`
	Refused []FamilyRefused      `json:"refused"`
	New     []string             `json:"new"`
}

type FamilyMemberChange struct {
	ProductID int64    `json:"productId"`
	Name      string   `json:"name"`
	NewName   string   `json:"newName"`
	OwnPrice  bool     `json:"ownPrice"`
	Changes   []string `json:"changes"`
}

type FamilyRefused struct {
	ProductID int64  `json:"productId"`
	Name      string `json:"name"`
	Why       string `json:"why"`
}

type FamilySummary struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Variants int    `json:"variants"`
	Stock    string `json:"stock"`
}

type FamilyDetail struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	CategoryID     int64           `json:"categoryId"`
	UnitID         int64           `json:"unitId"`
	TaxRate        string          `json:"taxRate"`
	SupplierID     int64           `json:"supplierId"`
	HasExpiry      bool            `json:"hasExpiry"`
	TrackSerial    bool            `json:"trackSerial"`
	WarrantyMonths int             `json:"warrantyMonths"`
	Picture        string          `json:"picture"`
	PictureMissing bool            `json:"pictureMissing"`
	SellingPrice   string          `json:"sellingPrice"`
	WholesalePrice string          `json:"wholesalePrice"`
	CostPrice      string          `json:"costPrice"`
	Barcode        string          `json:"barcode"`
	Levels         []FamilyLevel   `json:"levels"`
	Variants       []FamilyVariant `json:"variants"`
}

type FamilyLevel struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	Position int           `json:"position"`
	Values   []FamilyValue `json:"values"`
	Skips    []FamilySkip  `json:"skips"` // shared values a parent leaves out (VAR-2)
}

type FamilySkip struct {
	ParentID int64 `json:"parentId"`
	ValueID  int64 `json:"valueId"`
}

// FamilySkipsRequest: which shared values of a level one parent leaves out.
type FamilySkipsRequest struct {
	ParentID int64   `json:"parentId"`
	ValueIDs []int64 `json:"valueIds"`
}

type FamilyValue struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parentId"` // 0 = shared
	Text     string `json:"text"`
	Price    string `json:"price"` // "" = sets no price
	Whole    string `json:"whole"`
	Cost     string `json:"cost"`
}

type FamilyVariant struct {
	ProductID      int64    `json:"productId"`
	Name           string   `json:"name"`
	Values         []string `json:"values"`
	ValueIDs       []int64  `json:"valueIds"`
	Barcode        string   `json:"barcode"`
	SellingPrice   string   `json:"sellingPrice"`
	WholesalePrice string   `json:"wholesalePrice"`
	CostPrice      string   `json:"costPrice"`
	OwnPrice       bool     `json:"ownPrice"`
	OwnPicture     bool     `json:"ownPicture"`
	Picture        string   `json:"picture"`
	Active         bool     `json:"active"`
	Stock          string   `json:"stock"`
}

// VariantOwnRequest switches a variant's own price / picture; a missing one stays.
type VariantOwnRequest struct {
	Price   *bool `json:"price,omitempty" tstype:",optional"`
	Picture *bool `json:"picture,omitempty" tstype:",optional"`
}
