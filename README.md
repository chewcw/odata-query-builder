# odata-query-builder

Zero-dependency Go library for building OData v4 query parameters with a fluent builder API.

## Installation

```bash
go get github.com/chewcw/odata-query-builder
```

## Quick Start

```go
package main

import (
	"fmt"
	odataqb "github.com/chewcw/odata-query-builder"
)

func main() {
	query := odataqb.New().
		Select("name", "email").
		Filter("status").Eq("active").
		Top(10).
		Build()

	fmt.Println(query)
	// Output: $select=name,email&$filter=status eq 'active'&$top=10
}
```

## Features

- **Zero dependencies** — stdlib only
- **Fluent API** — chainable builder methods
- **Full OData v4 + custom params** — `$select`, `$filter`, `$expand`, `$orderby`, `$top`, `$skip`, `$count`, `$search`, plus arbitrary key=value parameters
- **Nested `$expand`** — with sub-query callbacks
- **Type-safe values** — strings auto-quoted/escaped, numbers/booleans unquoted
- **Nil-safe** — nil pointers for `$top`, `$skip`, `$count` are omitted (no `$top=0` noise)

## API Reference

### QueryBuilder

```go
func New() *QueryBuilder
```

Creates a new query builder.

#### Selection

```go
func (qb *QueryBuilder) Select(fields ...string) *QueryBuilder
func (qb *QueryBuilder) And(fields ...string) *QueryBuilder
```

Add fields to `$select`. `And` is an alias for `Select`.

```go
odataqb.New().Select("name", "email").Build()
// $select=name,email
```

#### Filtering

```go
func (qb *QueryBuilder) Filter(field string) *FilterBuilder
func (qb *QueryBuilder) OrFilter(field string) *FilterBuilder
```

Start a filter condition. Subsequent calls to `Filter` are implicitly ANDed; use `OrFilter` for OR logic.

```go
odataqb.New().
    Filter("status").Eq("active").
    Filter("age").Gt(18).
    Build()
// $filter=status eq 'active' and age gt 18

odataqb.New().
    Filter("status").Eq("active").
    OrFilter("role").Eq("admin").
    Build()
// $filter=status eq 'active' or role eq 'admin'
```

#### Filter Operators (on `FilterBuilder`)

| Method | OData Operator | Example |
|--------|----------------|---------|
| `Eq(value)` | `eq` | `Filter("status").Eq("active")` |
| `Ne(value)` | `ne` | `Filter("status").Ne("deleted")` |
| `Gt(value)` | `gt` | `Filter("price").Gt(100)` |
| `Ge(value)` | `ge` | `Filter("price").Ge(0)` |
| `Lt(value)` | `lt` | `Filter("price").Lt(50.5)` |
| `Le(value)` | `le` | `Filter("price").Le(99.99)` |
| `Contains(s)` | `contains` | `Filter("name").Contains("john")` |
| `StartsWith(s)` | `startswith` | `Filter("name").StartsWith("A")` |
| `EndsWith(s)` | `endswith` | `Filter("email").EndsWith(".com")` |
| `In(values...)` | `in` | `Filter("id").In(1, 2, 3)` |
| `Has(value)` | `has` | `Filter("style").Has("Sales.Color'Yellow'")` |
| `Not()` | `not` | `Filter("status").Not().Eq("deleted")` |

```go
// String values are auto-quoted and escaped (O'Brien -> 'O''Brien')
Filter("name").Eq("O'Brien")  // name eq 'O''Brien'

// Numbers and booleans are unquoted
Filter("age").Eq(42)          // age eq 42
Filter("enabled").Eq(true)    // enabled eq true
```


#### Grouping

```go
func (qb *QueryBuilder) FilterGroup(fn func(*FilterGroup)) *QueryBuilder
func (qb *QueryBuilder) OrFilterGroup(fn func(*FilterGroup)) *QueryBuilder
```

Create parenthesized filter groups for complex boolean logic. Follows the same callback pattern as `Expand`.

```go
odataqb.New().
    FilterGroup(func(g *odataqb.FilterGroup) {
        g.Filter("Category").Eq("Electronics")
        g.OrFilter("Category").Eq("Appliances")
    }).
    Filter("Price").Lt(500).
    Build()
// $filter=(Category eq 'Electronics' or Category eq 'Appliances') and Price lt 500
```

Groups can be nested:

```go
odataqb.New().
    FilterGroup(func(g *odataqb.FilterGroup) {
        g.Filter("Region").Eq("West")
        g.FilterGroup(func(g2 *odataqb.FilterGroup) {
            g2.Filter("Status").Eq("Active")
            g2.OrFilter("Priority").Eq("High")
        })
    }).
    OrFilter("IsGlobal").Eq(true).
    Build()
// $filter=(Region eq 'West' and (Status eq 'Active' or Priority eq 'High')) or IsGlobal eq true
```

Inside a `FilterGroup` callback, all filter operators are available: `Eq`, `Ne`, `Gt`, `Ge`, `Lt`, `Le`, `Contains`, `StartsWith`, `EndsWith`, `In`, `Has`, and `Not` (applies to the next condition or subgroup).

#### Expand

```go
func (qb *QueryBuilder) Expand(prop string, nested func(*QueryBuilder)) *QueryBuilder
```

Add `$expand` with optional nested query builder.

```go
// Simple expand
odataqb.New().Expand("Orders", nil).Build()
// $expand=Orders

// Nested expand with sub-query
odataqb.New().Expand("Orders", func(sq *odataqb.QueryBuilder) {
    sq.Select("id", "price").Top(5)
}).Build()
// $expand=Orders($select=id,price;$top=5)

// Multiple expands
odataqb.New().
    Expand("Orders", nil).
    Expand("Profile", func(sq *odataqb.QueryBuilder) {
        sq.Select("name", "avatar")
    }).Build()
// $expand=Orders,Profile($select=name,avatar)
```

#### Ordering

```go
func (qb *QueryBuilder) OrderBy(fields ...string) *QueryBuilder
func (qb *QueryBuilder) OrderByDesc(fields ...string) *QueryBuilder
```

```go
odataqb.New().OrderBy("name", "age").Build()
// $orderby=name,age

odataqb.New().OrderByDesc("created").Build()
// $orderby=created desc

odataqb.New().OrderBy("name").OrderByDesc("age").Build()
// $orderby=name,age desc
```

#### Pagination

```go
func (qb *QueryBuilder) Top(n int) *QueryBuilder
func (qb *QueryBuilder) Skip(n int) *QueryBuilder
```

```go
odataqb.New().Top(10).Skip(20).Build()
// $top=10&$skip=20
```

Nil pointers are omitted — `Top(0)` produces `$top=0`, but `Top(-1)` is not validated (serializes as-is).

#### Count & Search

```go
func (qb *QueryBuilder) Count() *QueryBuilder
func (qb *QueryBuilder) Search(term string) *QueryBuilder
```

```go
odataqb.New().Count().Build()
// $count=true

odataqb.New().Search("john").Build()
// $search=john
```

#### Custom Parameters

```go
func (qb *QueryBuilder) Param(key, value string) *QueryBuilder
```

Add arbitrary query parameters beyond the standard OData ones.

```go
odataqb.New().Param("Resolution", "5000").Build()
// Resolution=5000

odataqb.New().
    Select("name").
    Param("version", "2").
    Build()
// $select=name&version=2
```

Parameters are not URL-encoded — the caller handles encoding. Multiple calls with the same key produce multiple `&key=value` pairs.

#### Build

```go
func (qb *QueryBuilder) Build() string
```

Serializes all clauses into a URL query fragment (no leading `?`, no URL encoding — caller handles that).

```go
query := odataqb.New().Select("name").Filter("status").Eq("active").Build()
// $select=name&$filter=status eq 'active'

// Use with net/url
u := url.URL{Path: "/api/users", RawQuery: query}
// /api/users?$select=name&$filter=status%20eq%20%27active%27
```

## Full Example

```go
query := odataqb.New().
    Select("name", "email", "age").
    Filter("status").Eq("active").
    Filter("age").Gt(18).
    OrFilter("role").Eq("admin").
    OrderBy("name").
    OrderByDesc("age").
    Top(25).
    Skip(50).
    Count().
    Search("john").
    Param("version", "2").
    Build()

// $select=name,email,age&$filter=status eq 'active' and age gt 18 or role eq 'admin'&$search=john&$orderby=name,age desc&$top=25&$skip=50&$count=true&version=2
```

## Testing

```bash
go test ./... -v -cover
```

## License

MIT