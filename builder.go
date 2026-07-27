package odataqb

import (
	"fmt"
	"net/url"
	"strings"
)


type orderByClause struct {
	field string
	desc  bool
}

type expandClause struct {
	property string
	query    *QueryBuilder
}

type paramClause struct {
	key   string
	value string
}
type QueryBuilder struct {
	selects  []string
	filters  []filterNode
	expands  []expandClause
	orderBys []orderByClause
	search   string
	top      *int
	skip     *int
	count    *bool
	params   []paramClause
}
func New() *QueryBuilder {
	return &QueryBuilder{}
}

func (qb *QueryBuilder) Select(fields ...string) *QueryBuilder {
	qb.selects = append(qb.selects, fields...)
	return qb
}

func (qb *QueryBuilder) And(fields ...string) *QueryBuilder {
	return qb.Select(fields...)
}

func (qb *QueryBuilder) Filter(field string) *FilterBuilder {
	return &FilterBuilder{
		qb:    qb,
		field: field,
		logic: "and",
	}
}

func (qb *QueryBuilder) OrFilter(field string) *FilterBuilder {
	return &FilterBuilder{
		qb:    qb,
		field: field,
		logic: "or",
	}
}

func (qb *QueryBuilder) Top(n int) *QueryBuilder {
	qb.top = &n
	return qb
}

func (qb *QueryBuilder) Skip(n int) *QueryBuilder {
	qb.skip = &n
	return qb
}

func (qb *QueryBuilder) Count() *QueryBuilder {
	t := true
	qb.count = &t
	return qb
}

func (qb *QueryBuilder) Search(term string) *QueryBuilder {
	qb.search = term
	return qb
}

func (qb *QueryBuilder) OrderBy(fields ...string) *QueryBuilder {
	for _, f := range fields {
		qb.orderBys = append(qb.orderBys, orderByClause{field: f})
	}
	return qb
}

func (qb *QueryBuilder) OrderByDesc(fields ...string) *QueryBuilder {
	for _, f := range fields {
		qb.orderBys = append(qb.orderBys, orderByClause{field: f, desc: true})
	}
	return qb
}

func (qb *QueryBuilder) Expand(prop string, nested func(*QueryBuilder)) *QueryBuilder {
	ec := expandClause{property: prop}
	if nested != nil {
		sq := New()
		nested(sq)
		ec.query = sq
	}
	qb.expands = append(qb.expands, ec)
	return qb
}

func (qb *QueryBuilder) Param(key, value string) *QueryBuilder {
	qb.params = append(qb.params, paramClause{key: key, value: value})
	return qb
}

func (qb *QueryBuilder) FilterGroup(fn func(*FilterGroup)) *QueryBuilder {
	g := &FilterGroup{}
	fn(g)
	if len(g.nodes) > 0 {
		qb.filters = append(qb.filters, filterNode{
			children: g.nodes,
			logic:    "and",
		})
	}
	return qb
}

func (qb *QueryBuilder) OrFilterGroup(fn func(*FilterGroup)) *QueryBuilder {
	g := &FilterGroup{}
	fn(g)
	if len(g.nodes) > 0 {
		qb.filters = append(qb.filters, filterNode{
			children: g.nodes,
			logic:    "or",
		})
	}
	return qb
}

func (qb *QueryBuilder) Build() string {
	return qb.build("&")
}

func (qb *QueryBuilder) build(sep string) string {
	var parts []string
	if len(qb.selects) > 0 {
		parts = append(parts, "$select="+strings.Join(qb.selects, ","))
	}
	if len(qb.expands) > 0 {
		var items []string
		for _, e := range qb.expands {
			if e.query != nil {
				nested := e.query.build(";")
				if nested != "" {
					items = append(items, e.property+"("+nested+")")
				} else {
					items = append(items, e.property)
				}
			} else {
				items = append(items, e.property)
			}
		}
		parts = append(parts, "$expand="+strings.Join(items, ","))
	}
	if len(qb.filters) > 0 {
		var exprs []string
		for i, n := range qb.filters {
			expr := serializeNode(n)
			if i > 0 {
				expr = n.logic + " " + expr
			}
			exprs = append(exprs, expr)
		}
		parts = append(parts, "$filter="+strings.Join(exprs, " "))
	}
	if qb.search != "" {
		parts = append(parts, "$search="+strings.ReplaceAll(url.QueryEscape(qb.search), "+", "%20"))
	}
	if len(qb.orderBys) > 0 {
		var items []string
		for _, o := range qb.orderBys {
			if o.desc {
				items = append(items, o.field+" desc")
			} else {
				items = append(items, o.field)
			}
		}
		parts = append(parts, "$orderby="+strings.Join(items, ","))
	}
	if qb.top != nil {
		parts = append(parts, fmt.Sprintf("$top=%d", *qb.top))
	}
	if qb.skip != nil {
		parts = append(parts, fmt.Sprintf("$skip=%d", *qb.skip))
	}
	if qb.count != nil && *qb.count {
		parts = append(parts, "$count=true")
	}
	for _, p := range qb.params {
		parts = append(parts, p.key+"="+p.value)
	}
	return strings.Join(parts, sep)
}
