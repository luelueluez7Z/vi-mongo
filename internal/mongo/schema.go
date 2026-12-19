package mongo

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	DefaultSchemaSampleSize = 300
	schemaSampleTimeout     = 3 * time.Second
)

// FieldInfo describes a field discovered in a collection. Path is the dotted
// path (e.g. "items.sku"); Types lists the observed BSON types ordered from
// most to least frequent.
type FieldInfo struct {
	Path  string
	Types []string
}

// TypeLabel returns a compact type summary for display next to a field name.
func (f FieldInfo) TypeLabel() string {
	return strings.Join(f.Types, " | ")
}

type schemaCollector struct {
	stats map[string]map[string]int
}

func newSchemaCollector() *schemaCollector {
	return &schemaCollector{stats: make(map[string]map[string]int)}
}

func (c *schemaCollector) addType(path, typeName string) {
	if path == "" {
		return
	}
	types, ok := c.stats[path]
	if !ok {
		types = make(map[string]int)
		c.stats[path] = types
	}
	types[typeName]++
}

func (c *schemaCollector) addDocument(doc primitive.M) {
	c.walkMap(map[string]any(doc), "")
}

func (c *schemaCollector) walkMap(m map[string]any, prefix string) {
	for key, value := range m {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		c.walkValue(path, value, true)
	}
}

func (c *schemaCollector) walkD(d primitive.D, prefix string) {
	for _, elem := range d {
		path := elem.Key
		if prefix != "" {
			path = prefix + "." + elem.Key
		}
		c.walkValue(path, elem.Value, true)
	}
}

func (c *schemaCollector) walkValue(path string, value any, record bool) {
	switch v := value.(type) {
	case primitive.M:
		if record {
			c.addType(path, "object")
		}
		c.walkMap(map[string]any(v), path)
	case map[string]any:
		if record {
			c.addType(path, "object")
		}
		c.walkMap(v, path)
	case primitive.D:
		if record {
			c.addType(path, "object")
		}
		c.walkD(v, path)
	case primitive.A:
		c.walkArray(path, []any(v), record)
	case []any:
		c.walkArray(path, v, record)
	default:
		if record {
			c.addType(path, schemaTypeName(value))
		}
	}
}

func (c *schemaCollector) walkArray(path string, elems []any, record bool) {
	elemTypes := make(map[string]int)
	for _, elem := range elems {
		switch v := elem.(type) {
		case primitive.M:
			elemTypes["object"]++
			c.walkMap(map[string]any(v), path)
		case map[string]any:
			elemTypes["object"]++
			c.walkMap(v, path)
		case primitive.D:
			elemTypes["object"]++
			c.walkD(v, path)
		case primitive.A:
			elemTypes["array"]++
			c.walkArray(path, []any(v), false)
		case []any:
			elemTypes["array"]++
			c.walkArray(path, v, false)
		default:
			elemTypes[schemaTypeName(elem)]++
		}
	}
	if record {
		c.addType(path, arrayTypeLabel(elemTypes))
	}
}

func arrayTypeLabel(elemTypes map[string]int) string {
	if len(elemTypes) == 0 {
		return "array"
	}
	names := make([]string, 0, len(elemTypes))
	for name := range elemTypes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if elemTypes[names[i]] != elemTypes[names[j]] {
			return elemTypes[names[i]] > elemTypes[names[j]]
		}
		return names[i] < names[j]
	})
	return "array<" + strings.Join(names, "|") + ">"
}

func schemaTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "bool"
	case int32:
		return "int"
	case int64:
		return "long"
	case float64:
		return "double"
	case primitive.Decimal128:
		return "decimal"
	case primitive.ObjectID:
		return "objectId"
	case primitive.DateTime:
		return "date"
	case primitive.Timestamp:
		return "timestamp"
	case primitive.Binary:
		return "binData"
	case primitive.Regex:
		return "regex"
	case primitive.M, map[string]any, primitive.D:
		return "object"
	case primitive.A, []any:
		return "array"
	case primitive.MinKey:
		return "minKey"
	case primitive.MaxKey:
		return "maxKey"
	case primitive.JavaScript:
		return "javascript"
	case primitive.CodeWithScope:
		return "javascriptWithScope"
	default:
		return "mixed"
	}
}

func (c *schemaCollector) fields() []FieldInfo {
	result := make([]FieldInfo, 0, len(c.stats))
	for path, typeCounts := range c.stats {
		types := make([]string, 0, len(typeCounts))
		for name := range typeCounts {
			types = append(types, name)
		}
		sort.Slice(types, func(i, j int) bool {
			if typeCounts[types[i]] != typeCounts[types[j]] {
				return typeCounts[types[i]] > typeCounts[types[j]]
			}
			return types[i] < types[j]
		})
		result = append(result, FieldInfo{Path: path, Types: types})
	}
	sortFieldInfos(result)
	return result
}

func sortFieldInfos(fields []FieldInfo) {
	sort.Slice(fields, func(i, j int) bool {
		li := strings.ToLower(fields[i].Path)
		lj := strings.ToLower(fields[j].Path)
		if li != lj {
			return li < lj
		}
		return fields[i].Path < fields[j].Path
	})
}

// FieldsFromDocuments collects dotted field paths and types from documents.
func FieldsFromDocuments(docs []primitive.M) []FieldInfo {
	collector := newSchemaCollector()
	for _, doc := range docs {
		collector.addDocument(doc)
	}
	return collector.fields()
}

// SampleSchema samples documents from a collection and returns the discovered
// fields. It uses $sample and falls back to a plain find if sampling fails.
func (d *Dao) SampleSchema(ctx context.Context, dbName, collName string, limit int) ([]FieldInfo, error) {
	if d == nil || d.client == nil {
		return nil, fmt.Errorf("no mongo client")
	}
	if limit <= 0 {
		limit = DefaultSchemaSampleSize
	}

	coll := d.client.Database(dbName).Collection(collName)
	sampleStage := bson.D{{Key: "$sample", Value: bson.D{{Key: "size", Value: limit}}}}
	cursor, err := coll.Aggregate(ctx, mongo.Pipeline{sampleStage}, options.Aggregate().SetMaxTime(schemaSampleTimeout))
	if err != nil {
		cursor, err = coll.Find(ctx, bson.D{}, options.Find().SetLimit(int64(limit)).SetMaxTime(schemaSampleTimeout))
		if err != nil {
			return nil, fmt.Errorf("sample schema for %s.%s: %w", dbName, collName, err)
		}
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	collector := newSchemaCollector()
	for cursor.Next(ctx) {
		var doc primitive.M
		if err := cursor.Decode(&doc); err != nil {
			continue
		}
		collector.addDocument(doc)
	}
	fields := collector.fields()
	if err := cursor.Err(); err != nil {
		return fields, err
	}
	return fields, nil
}

// FieldPaths returns all field paths as a plain slice.
func FieldPaths(fields []FieldInfo) []string {
	paths := make([]string, 0, len(fields))
	for _, f := range fields {
		paths = append(paths, f.Path)
	}
	return paths
}

// MergeFieldInfos merges extra fields into base, combining type information
// for paths present in both.
func MergeFieldInfos(base, extra []FieldInfo) []FieldInfo {
	byPath := make(map[string]*FieldInfo, len(base)+len(extra))
	order := make([]string, 0, len(base)+len(extra))
	add := func(f FieldInfo) {
		existing, ok := byPath[f.Path]
		if !ok {
			cp := FieldInfo{Path: f.Path, Types: append([]string{}, f.Types...)}
			byPath[f.Path] = &cp
			order = append(order, f.Path)
			return
		}
		for _, t := range f.Types {
			found := false
			for _, et := range existing.Types {
				if et == t {
					found = true
					break
				}
			}
			if !found {
				existing.Types = append(existing.Types, t)
			}
		}
	}
	for _, f := range base {
		add(f)
	}
	for _, f := range extra {
		add(f)
	}
	out := make([]FieldInfo, 0, len(order))
	for _, p := range order {
		out = append(out, *byPath[p])
	}
	sortFieldInfos(out)
	return out
}
