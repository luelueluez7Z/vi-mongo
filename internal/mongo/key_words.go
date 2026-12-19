package mongo

var (
	objectID = MongoKeyword{
		Display:     "ObjectId(\"\")",
		InsertText:  "ObjectId(\"<$0>\")",
		Description: "ObjectId is a 12-byte BSON type",
	}
	bsonTypes = []MongoKeyword{
		{
			Display:     "ISODate(\"\")",
			InsertText:  "ISODate(\"<$0>\")",
			Description: "ISODate represents a date in ISO 8601 format",
		},
		{
			Display:     "NumberDecimal()",
			InsertText:  "NumberDecimal(<$0>)",
			Description: "NumberDecimal is a 128-bit decimal-based floating-point (Decimal128)",
		},
		{
			Display:     "NumberLong()",
			InsertText:  "NumberLong(<$0>)",
			Description: "NumberLong is a 64-bit integer",
		},
		{
			Display:     "NumberInt()",
			InsertText:  "NumberInt(<$0>)",
			Description: "NumberInt is a 32-bit integer",
		},
		{
			Display:     "Timestamp()",
			InsertText:  "Timestamp(<$0>)",
			Description: "Timestamp is a BSON timestamp type",
		},
		{
			Display:     "BinData()",
			InsertText:  "BinData(<$0>)",
			Description: "BinData is a BSON binary data type",
		},
		{
			Display:     "MinKey",
			InsertText:  "MinKey",
			Description: "MinKey compares lower than all other BSON types",
		},
		{
			Display:     "MaxKey",
			InsertText:  "MaxKey",
			Description: "MaxKey compares higher than all other BSON types",
		},
		{
			Display:     "RegExp(\"\")",
			InsertText:  "RegExp(\"<$0>\")",
			Description: "RegExp represents a regular expression",
		},
	}
	comparisonOperators = []MongoKeyword{
		{
			Display:     "$eq",
			InsertText:  "$eq: ",
			Description: "Matches values that are equal to a specified value.",
		},
		{
			Display:     "$gt",
			InsertText:  "$gt: ",
			Description: "Matches values that are greater than a specified value.",
		},
		{
			Display:     "$gte",
			InsertText:  "$gte: ",
			Description: "Matches values that are greater than or equal to a specified value.",
		},
		{
			Display:     "$in",
			InsertText:  "$in: [<$0>]",
			Description: "Matches any of the values specified in an array.",
		},
		{
			Display:     "$lt",
			InsertText:  "$lt: ",
			Description: "Matches values that are less than a specified value.",
		},
		{
			Display:     "$lte",
			InsertText:  "$lte: ",
			Description: "Matches values that are less than or equal to a specified value.",
		},
		{
			Display:     "$ne",
			InsertText:  "$ne: ",
			Description: "Matches all values that are not equal to a specified value.",
		},
		{
			Display:     "$nin",
			InsertText:  "$nin: [<$0>]",
			Description: "Matches none of the values specified in an array.",
		},
	}
	logicalOperators = []MongoKeyword{
		{
			Display:     "$and",
			InsertText:  "$and: [<$0>]",
			Description: "Performs a logical AND operation on an array of two or more expressions.",
		},
		{
			Display:     "$not",
			InsertText:  "$not: ",
			Description: "Inverts the effect of a query expression.",
		},
		{
			Display:     "$nor",
			InsertText:  "$nor: [<$0>]",
			Description: "Performs a logical NOR operation on an array of two or more expressions.",
		},
		{
			Display:     "$or",
			InsertText:  "$or: [<$0>]",
			Description: "Performs a logical OR operation on an array of two or more expressions.",
		},
	}
	elementOperators = []MongoKeyword{
		{
			Display:     "$exists",
			InsertText:  "$exists: ",
			Description: "Matches documents that have the specified field.",
		},
		{
			Display:     "$type",
			InsertText:  "$type: ",
			Description: "Selects documents if a field is of the specified type.",
		},
	}
	evaluationOperators = []MongoKeyword{
		{
			Display:     "$expr",
			InsertText:  "$expr: {<$0>}",
			Description: "Allows the use of aggregation expressions within the query language.",
		},
		{
			Display:     "$jsonSchema",
			InsertText:  "$jsonSchema: ",
			Description: "Validate documents against the given JSON Schema.",
		},
		{
			Display:     "$mod",
			InsertText:  "$mod: [<$0>]",
			Description: "Performs a modulo operation on the value of a field and selects documents with a specified result.",
		},
		{
			Display:     "$regex",
			InsertText:  "$regex: \"<$0>\"",
			Description: "Matches values that match a specified regular expression.",
		},
		{
			Display:     "$regexWithOptions",
			InsertText:  "$regex: \"<$0>\", $options: \"<$1>\"",
			Description: "Matches values that match a specified regular expression with options.",
		},
		{
			Display:     "$text",
			InsertText:  "$text: {<$0>}",
			Description: "Performs text search.",
		},
		{
			Display:     "$where",
			InsertText:  "$where: ",
			Description: "Matches documents that satisfy a JavaScript expression.",
		},
	}
	geospatialOperators = []MongoKeyword{
		{
			Display:     "$geoIntersects",
			InsertText:  "$geoIntersects: ",
			Description: "Selects geometries that intersect with a GeoJSON geometry.",
		},
		{
			Display:     "$geoWithin",
			InsertText:  "$geoWithin: ",
			Description: "Selects geometries within a bounding GeoJSON geometry.",
		},
		// Add similar entries for $near, $nearSphere, $box, $center, $centerSphere, $geometry, $maxDistance, $minDistance, $polygon
	}
	arrayOperators = []MongoKeyword{
		{
			Display:     "$all",
			InsertText:  "$all: [<$0>]",
			Description: "Matches arrays that contain all elements specified in the query.",
		},
		{
			Display:     "$elemMatch",
			InsertText:  "$elemMatch: {<$0>}",
			Description: "Matches documents that contain an array field with at least one element that matches all the specified query criteria.",
		},
		{
			Display:     "$size",
			InsertText:  "$size: ",
			Description: "Matches any array with the number of elements specified by the argument.",
		},
	}
	bitwiseOperators = []MongoKeyword{
		{
			Display:     "$bitsAllClear",
			InsertText:  "$bitsAllClear: ",
			Description: "Matches documents where all bits in the specified field are clear.",
		},
		{
			Display:     "$bitsAllSet",
			InsertText:  "$bitsAllSet: ",
			Description: "Matches documents where all bits in the specified field are set.",
		},
		{
			Display:     "$bitsAnyClear",
			InsertText:  "$bitsAnyClear: ",
			Description: "Matches documents where at least one bit in the specified field is clear.",
		},
		{
			Display:     "$bitsAnySet",
			InsertText:  "$bitsAnySet: ",
			Description: "Matches documents where at least one bit in the specified field is set.",
		},
	}
	projectionOperators = []MongoKeyword{
		{
			Display:     "$elemMatch",
			InsertText:  "$elemMatch: {<$0>}",
			Description: "Matches documents that contain an array field with at least one element that matches all the specified query criteria.",
		},
		{
			Display:     "$meta",
			InsertText:  "$meta: ",
			Description: "Matches documents that contain a field with the specified metadata.",
		},
		{
			Display:     "$slice",
			InsertText:  "$slice: ",
			Description: "Selects a portion of an array.",
		},
	}
	miscellaneousOperators = []MongoKeyword{
		{
			Display:     "$comment",
			InsertText:  "$comment: ",
			Description: "Adds a comment to the query.",
		},
		{
			Display:     "$rand",
			InsertText:  "$rand: ",
			Description: "Selects a random document from the collection.",
		},
		{
			Display:     "$natural",
			InsertText:  "$natural: ",
			Description: "Selects documents in natural order.",
		},
	}
	queryModifiers = []MongoKeyword{
		{
			Display:     "$comment",
			InsertText:  "$comment: ",
			Description: "Adds a comment to the query.",
		},
		{
			Display:     "$explain",
			InsertText:  "$explain: ",
			Description: "Returns information about the query plan.",
		},
		{
			Display:     "$hint",
			InsertText:  "$hint: ",
			Description: "Specifies the index to use for the query.",
		},
		{
			Display:     "$max",
			InsertText:  "$max: ",
			Description: "Specifies the maximum number of documents to return.",
		},
		{
			Display:     "$maxScan",
			InsertText:  "$maxScan: ",
			Description: "Specifies the maximum number of documents to scan.",
		},
		{
			Display:     "$maxTimeMS",
			InsertText:  "$maxTimeMS: ",
			Description: "Specifies the maximum time in milliseconds to spend on the query.",
		},
		{
			Display:     "$min",
			InsertText:  "$min: ",
			Description: "Specifies the minimum number of documents to return.",
		},
		{
			Display:     "$orderby",
			InsertText:  "$orderby: ",
			Description: "Specifies the order in which to return documents.",
		},
		{
			Display:     "$returnKey",
			InsertText:  "$returnKey: ",
			Description: "Returns only the specified fields.",
		},
		{
			Display:     "$showDiskLoc",
			InsertText:  "$showDiskLoc: ",
			Description: "Returns the location of the documents on disk.",
		},
		{
			Display:     "$snapshot",
			InsertText:  "$snapshot: ",
			Description: "Returns a snapshot of the collection at the time the query is executed.",
		},
		{
			Display:     "$natural",
			InsertText:  "$natural: ",
			Description: "Selects documents in natural order.",
		},
	}
	aggregationPipelineOperators = []MongoKeyword{
		{
			Display:     "$addFields",
			InsertText:  "$addFields: { <$0> }",
			Description: "Adds new fields to the documents in the pipeline.",
		},
		{
			Display:     "$bucket",
			InsertText:  "$bucket: { groupBy: \"$<$0>\", boundaries: [<$1>], default: \"Other\", output: { <$2> } }",
			Description: "Groups documents into buckets based on a specified expression.",
		},
		{
			Display:     "$bucketAuto",
			InsertText:  "$bucketAuto: { groupBy: \"$<$0>\", buckets: 5 }",
			Description: "Groups documents into a fixed number of buckets automatically.",
		},
		{
			Display:     "$collStats",
			InsertText:  "$collStats: { latencyStats: {}, storageStats: {}, count: {} }",
			Description: "Returns statistics about the collection.",
		},
		{
			Display:     "$count",
			InsertText:  "$count: \"<$0>\"",
			Description: "Counts documents and stores the result in a field.",
		},
		{
			Display:     "$facet",
			InsertText:  "$facet: { <$0>: [<$1>] }",
			Description: "Processes multiple aggregation pipelines within a single stage.",
		},
		{
			Display:     "$geoNear",
			InsertText:  "$geoNear: { near: { type: \"Point\", coordinates: [<$0>] }, distanceField: \"<$1>\", spherical: true }",
			Description: "Finds the nearest documents to a specified point.",
		},
		{
			Display:     "$graphLookup",
			InsertText:  "$graphLookup: { from: \"<$0>\", startWith: \"<$1>\", connectFromField: \"<$2>\", connectToField: \"<$3>\", as: \"<$4>\" }",
			Description: "Performs a recursive graph lookup on a collection.",
		},
		{
			Display:     "$group",
			InsertText:  "$group: { _id: \"$<$0>\" }",
			Description: "Groups documents by a specified expression.",
		},
		{
			Display:     "$indexStats",
			InsertText:  "$indexStats: {}",
			Description: "Returns statistics about the indexes on the collection.",
		},
		{
			Display:     "$limit",
			InsertText:  "$limit: <$0>",
			Description: "Limits the number of documents returned.",
		},
		{
			Display:     "$listSessions",
			InsertText:  "$listSessions: {}",
			Description: "Returns a list of all sessions in the database.",
		},
		{
			Display:     "$listLocalSessions",
			InsertText:  "$listLocalSessions: {}",
			Description: "Returns a list of all local sessions in the database.",
		},
		{
			Display:     "$lookup",
			InsertText:  "$lookup: { from: \"<$0>\", localField: \"<$1>\", foreignField: \"<$2>\", as: \"<$3>\" }",
			Description: "Joins two collections on a local and foreign field.",
		},
		{
			Display:     "$lookupPipeline",
			InsertText:  "$lookup: { from: \"<$0>\", let: {}, pipeline: [<$1>], as: \"<$2>\" }",
			Description: "Joins a collection using a sub-pipeline (uncorrelated or let-based).",
		},
		{
			Display:     "$match",
			InsertText:  "$match: { <$0> }",
			Description: "Filters documents based on a specified expression.",
		},
		{
			Display:     "$merge",
			InsertText:  "$merge: { into: \"<$0>\", on: \"_id\", whenMatched: \"merge\", whenNotMatched: \"insert\" }",
			Description: "Merges pipeline output into a collection.",
		},
		{
			Display:     "$out",
			InsertText:  "$out: \"<$0>\"",
			Description: "Writes the output of the pipeline to a specified collection.",
		},
		{
			Display:     "$planCacheStats",
			InsertText:  "$planCacheStats: {}",
			Description: "Returns statistics about the plan cache.",
		},
		{
			Display:     "$project",
			InsertText:  "$project: { <$0>: 1 }",
			Description: "Selects or computes fields to include in the output.",
		},
		{
			Display:     "$redact",
			InsertText:  "$redact: { $cond: { if: { <$0> }, then: \"$$DESCEND\", else: \"$$PRUNE\" } }",
			Description: "Restricts document content based on a condition.",
		},
		{
			Display:     "$replaceRoot",
			InsertText:  "$replaceRoot: { newRoot: \"$<$0>\" }",
			Description: "Replaces the root document with a specified embedded document.",
		},
		{
			Display:     "$replaceWith",
			InsertText:  "$replaceWith: \"$<$0>\"",
			Description: "Replaces the root document with a specified expression.",
		},
		{
			Display:     "$sample",
			InsertText:  "$sample: { size: <$0> }",
			Description: "Randomly selects a specified number of documents from the collection.",
		},
		{
			Display:     "$set",
			InsertText:  "$set: { <$0> }",
			Description: "Sets the value of a specified field in the output.",
		},
		{
			Display:     "$skip",
			InsertText:  "$skip: <$0>",
			Description: "Skips a specified number of documents in the output.",
		},
		{
			Display:     "$sort",
			InsertText:  "$sort: { <$0>: 1 }",
			Description: "Sorts the output. Use 1 for ascending, -1 for descending.",
		},
		{
			Display:     "$sortByCount",
			InsertText:  "$sortByCount: \"$<$0>\"",
			Description: "Groups by a field and sorts by the count of documents in each group.",
		},
		{
			Display:     "$unset",
			InsertText:  "$unset: \"<$0>\"",
			Description: "Removes a specified field from the output.",
		},
		{
			Display:     "$unwind",
			InsertText:  "$unwind: { path: \"$<$0>\", preserveNullAndEmptyArrays: false }",
			Description: "Deconstructs an array field into separate documents.",
		},
	}
	updateOperators = []MongoKeyword{
		{
			Display:     "$addToSet",
			InsertText:  "$addToSet: {<$0>}",
			Description: "Adds all elements of a specified array to a set in the document.",
		},
		{
			Display:     "$currentDate",
			InsertText:  "$currentDate: ",
			Description: "Sets the value of a specified field to the current date.",
		},
		{
			Display:     "$inc",
			InsertText:  "$inc: {<$0>}",
			Description: "Increments the value of a specified field by a specified amount.",
		},
		{
			Display:     "$min",
			InsertText:  "$min: {<$0>}",
			Description: "Sets the value of a specified field to the minimum of its current value and a specified value.",
		},
		{
			Display:     "$max",
			InsertText:  "$max: {<$0>}",
			Description: "Sets the value of a specified field to the maximum of its current value and a specified value.",
		},
		{
			Display:     "$mul",
			InsertText:  "$mul: {<$0>}",
			Description: "Multiplies the value of a specified field by a specified amount.",
		},
		{
			Display:     "$pop",
			InsertText:  "$pop: {<$0>}",
			Description: "Removes the first or last element from an array in the document.",
		},
		{
			Display:     "$pull",
			InsertText:  "$pull: {<$0>}",
			Description: "Removes all occurrences of a specified value from an array in the document.",
		},
		{
			Display:     "$push",
			InsertText:  "$push: {<$0>}",
			Description: "Adds a specified value to an array in the document.",
		},
		{
			Display:     "$rename",
			InsertText:  "$rename: {<$0>}",
			Description: "Renames a specified field in the document.",
		},
		{
			Display:     "$set",
			InsertText:  "$set: {<$0>}",
			Description: "Sets the value of a specified field in the document.",
		},
		{
			Display:     "$setOnInsert",
			InsertText:  "$setOnInsert: {<$0>}",
			Description: "Sets the value of a specified field in the document only when the document is inserted.",
		},
		{
			Display:     "$unset",
			InsertText:  "$unset: {<$0>}",
			Description: "Removes a specified field from the document.",
		},
	}
)

// MongoKeyword represents single mongo keyword
// Display is displayed in autocomplete
// InsertText is inserted into input, use <$i> marker to mark position
// for cursor, if empty then cursor moves to the end of the text
// Description is displayed in autocomplete description
type MongoKeyword struct {
	Display     string
	InsertText  string
	Description string
}

type MongoAutocomplete struct {
	Operators []MongoKeyword
}

func NewMongoAutocomplete() *MongoAutocomplete {
	return &MongoAutocomplete{
		Operators: getMongoOperators(),
	}
}

func (m *MongoAutocomplete) GetOperatorByDisplay(display string) *MongoKeyword {
	for _, operator := range m.Operators {
		if operator.Display == display {
			return &operator
		}
	}

	return nil
}

// GetAggregationPipelineOperators returns the list of aggregation pipeline stage operators.
func GetAggregationPipelineOperators() []MongoKeyword {
	return aggregationPipelineOperators
}

// getMongoOperators returns list of all mongo operators
func getMongoOperators() []MongoKeyword {
	operators := []MongoKeyword{}

	operators = append(operators, objectID)
	operators = append(operators, bsonTypes...)
	operators = append(operators, comparisonOperators...)
	operators = append(operators, elementOperators...)
	operators = append(operators, evaluationOperators...)
	operators = append(operators, logicalOperators...)
	operators = append(operators, geospatialOperators...)
	operators = append(operators, arrayOperators...)
	operators = append(operators, bitwiseOperators...)
	operators = append(operators, projectionOperators...)
	operators = append(operators, miscellaneousOperators...)
	operators = append(operators, queryModifiers...)
	operators = append(operators, updateOperators...)

	return operators
}

// Mongo 4.2 aggregation expression operators (used inside $project, $addFields,
// $group, $expr, etc.).
var aggregationExpressionOperators = []MongoKeyword{
	// Arithmetic
	{Display: "$abs", InsertText: "$abs: ", Description: "绝对值"},
	{Display: "$add", InsertText: "$add: ", Description: "数字相加或日期加数字"},
	{Display: "$ceil", InsertText: "$ceil: ", Description: "向上取整"},
	{Display: "$divide", InsertText: "$divide: ", Description: "除法"},
	{Display: "$exp", InsertText: "$exp: ", Description: "e 的指数"},
	{Display: "$floor", InsertText: "$floor: ", Description: "向下取整"},
	{Display: "$ln", InsertText: "$ln: ", Description: "自然对数"},
	{Display: "$log", InsertText: "$log: ", Description: "指定底数对数"},
	{Display: "$log10", InsertText: "$log10: ", Description: "以 10 为底对数"},
	{Display: "$mod", InsertText: "$mod: ", Description: "取余"},
	{Display: "$multiply", InsertText: "$multiply: ", Description: "乘法"},
	{Display: "$pow", InsertText: "$pow: ", Description: "幂运算"},
	{Display: "$round", InsertText: "$round: ", Description: "四舍五入"},
	{Display: "$sqrt", InsertText: "$sqrt: ", Description: "平方根"},
	{Display: "$subtract", InsertText: "$subtract: ", Description: "减法"},
	{Display: "$trunc", InsertText: "$trunc: ", Description: "截断小数"},
	// Array
	{Display: "$arrayElemAt", InsertText: "$arrayElemAt: ", Description: "取数组指定下标元素"},
	{Display: "$arrayToObject", InsertText: "$arrayToObject: ", Description: "键值数组转对象"},
	{Display: "$concatArrays", InsertText: "$concatArrays: ", Description: "拼接数组"},
	{Display: "$filter", InsertText: "$filter: ", Description: "过滤数组"},
	{Display: "$in", InsertText: "$in: ", Description: "判断值是否在数组中"},
	{Display: "$indexOfArray", InsertText: "$indexOfArray: ", Description: "查找元素下标"},
	{Display: "$isArray", InsertText: "$isArray: ", Description: "判断是否为数组"},
	{Display: "$map", InsertText: "$map: ", Description: "数组映射"},
	{Display: "$objectToArray", InsertText: "$objectToArray: ", Description: "对象转键值数组"},
	{Display: "$range", InsertText: "$range: ", Description: "生成整数数组"},
	{Display: "$reduce", InsertText: "$reduce: ", Description: "数组归约"},
	{Display: "$reverseArray", InsertText: "$reverseArray: ", Description: "反转数组"},
	{Display: "$size", InsertText: "$size: ", Description: "数组长度"},
	{Display: "$slice", InsertText: "$slice: ", Description: "截取数组"},
	{Display: "$zip", InsertText: "$zip: ", Description: "按位置合并数组"},
	// Boolean / comparison
	{Display: "$and", InsertText: "$and: ", Description: "逻辑与"},
	{Display: "$not", InsertText: "$not: ", Description: "逻辑非"},
	{Display: "$or", InsertText: "$or: ", Description: "逻辑或"},
	{Display: "$cmp", InsertText: "$cmp: ", Description: "比较两个值"},
	{Display: "$eq", InsertText: "$eq: ", Description: "等于"},
	{Display: "$gt", InsertText: "$gt: ", Description: "大于"},
	{Display: "$gte", InsertText: "$gte: ", Description: "大于等于"},
	{Display: "$lt", InsertText: "$lt: ", Description: "小于"},
	{Display: "$lte", InsertText: "$lte: ", Description: "小于等于"},
	{Display: "$ne", InsertText: "$ne: ", Description: "不等于"},
	// Conditional / variables
	{Display: "$cond", InsertText: "$cond: ", Description: "三元条件"},
	{Display: "$ifNull", InsertText: "$ifNull: ", Description: "为空时取默认值"},
	{Display: "$switch", InsertText: "$switch: ", Description: "多分支条件"},
	{Display: "$let", InsertText: "$let: ", Description: "定义局部变量"},
	{Display: "$literal", InsertText: "$literal: ", Description: "原样返回字面量"},
	// Date
	{Display: "$dateFromParts", InsertText: "$dateFromParts: ", Description: "由各部分构造日期"},
	{Display: "$dateFromString", InsertText: "$dateFromString: ", Description: "字符串转日期"},
	{Display: "$dateToParts", InsertText: "$dateToParts: ", Description: "日期拆分为各部分"},
	{Display: "$dateToString", InsertText: "$dateToString: ", Description: "日期格式化字符串"},
	{Display: "$dayOfMonth", InsertText: "$dayOfMonth: ", Description: "月内第几天 (1-31)"},
	{Display: "$dayOfWeek", InsertText: "$dayOfWeek: ", Description: "星期几 (1=周日)"},
	{Display: "$dayOfYear", InsertText: "$dayOfYear: ", Description: "年内第几天"},
	{Display: "$hour", InsertText: "$hour: ", Description: "小时"},
	{Display: "$isoDayOfWeek", InsertText: "$isoDayOfWeek: ", Description: "ISO 星期几 (1=周一)"},
	{Display: "$isoWeek", InsertText: "$isoWeek: ", Description: "ISO 周数"},
	{Display: "$isoWeekYear", InsertText: "$isoWeekYear: ", Description: "ISO 周年"},
	{Display: "$millisecond", InsertText: "$millisecond: ", Description: "毫秒"},
	{Display: "$minute", InsertText: "$minute: ", Description: "分钟"},
	{Display: "$month", InsertText: "$month: ", Description: "月份"},
	{Display: "$second", InsertText: "$second: ", Description: "秒"},
	{Display: "$week", InsertText: "$week: ", Description: "周数"},
	{Display: "$year", InsertText: "$year: ", Description: "年份"},
	{Display: "$toDate", InsertText: "$toDate: ", Description: "转为日期"},
	// Object / set
	{Display: "$mergeObjects", InsertText: "$mergeObjects: ", Description: "合并对象"},
	{Display: "$allElementsTrue", InsertText: "$allElementsTrue: ", Description: "数组元素全为真"},
	{Display: "$anyElementTrue", InsertText: "$anyElementTrue: ", Description: "数组任一元素为真"},
	{Display: "$setDifference", InsertText: "$setDifference: ", Description: "集合差集"},
	{Display: "$setEquals", InsertText: "$setEquals: ", Description: "集合相等"},
	{Display: "$setIntersection", InsertText: "$setIntersection: ", Description: "集合交集"},
	{Display: "$setIsSubset", InsertText: "$setIsSubset: ", Description: "是否为子集"},
	{Display: "$setUnion", InsertText: "$setUnion: ", Description: "集合并集"},
	// String
	{Display: "$concat", InsertText: "$concat: ", Description: "拼接字符串"},
	{Display: "$indexOfBytes", InsertText: "$indexOfBytes: ", Description: "子串字节下标"},
	{Display: "$indexOfCP", InsertText: "$indexOfCP: ", Description: "子串字符下标"},
	{Display: "$ltrim", InsertText: "$ltrim: ", Description: "去除左侧空白"},
	{Display: "$regexFind", InsertText: "$regexFind: ", Description: "正则查找第一个匹配"},
	{Display: "$regexFindAll", InsertText: "$regexFindAll: ", Description: "正则查找全部匹配"},
	{Display: "$regexMatch", InsertText: "$regexMatch: ", Description: "正则是否匹配"},
	{Display: "$replaceOne", InsertText: "$replaceOne: ", Description: "替换第一个匹配"},
	{Display: "$rtrim", InsertText: "$rtrim: ", Description: "去除右侧空白"},
	{Display: "$split", InsertText: "$split: ", Description: "分割字符串"},
	{Display: "$strLenBytes", InsertText: "$strLenBytes: ", Description: "字符串字节长度"},
	{Display: "$strLenCP", InsertText: "$strLenCP: ", Description: "字符串字符数"},
	{Display: "$strcasecmp", InsertText: "$strcasecmp: ", Description: "忽略大小写比较"},
	{Display: "$substr", InsertText: "$substr: ", Description: "截取子串"},
	{Display: "$substrBytes", InsertText: "$substrBytes: ", Description: "按字节截取子串"},
	{Display: "$substrCP", InsertText: "$substrCP: ", Description: "按字符截取子串"},
	{Display: "$toLower", InsertText: "$toLower: ", Description: "转小写"},
	{Display: "$toUpper", InsertText: "$toUpper: ", Description: "转大写"},
	{Display: "$trim", InsertText: "$trim: ", Description: "去除两侧空白"},
	// Trigonometry
	{Display: "$sin", InsertText: "$sin: ", Description: "正弦"},
	{Display: "$cos", InsertText: "$cos: ", Description: "余弦"},
	{Display: "$tan", InsertText: "$tan: ", Description: "正切"},
	{Display: "$asin", InsertText: "$asin: ", Description: "反正弦"},
	{Display: "$acos", InsertText: "$acos: ", Description: "反余弦"},
	{Display: "$atan", InsertText: "$atan: ", Description: "反正切"},
	{Display: "$atan2", InsertText: "$atan2: ", Description: "四象限反正切"},
	{Display: "$asinh", InsertText: "$asinh: ", Description: "反双曲正弦"},
	{Display: "$acosh", InsertText: "$acosh: ", Description: "反双曲余弦"},
	{Display: "$atanh", InsertText: "$atanh: ", Description: "反双曲正切"},
	{Display: "$sinh", InsertText: "$sinh: ", Description: "双曲正弦"},
	{Display: "$cosh", InsertText: "$cosh: ", Description: "双曲余弦"},
	{Display: "$tanh", InsertText: "$tanh: ", Description: "双曲正切"},
	{Display: "$degreesToRadians", InsertText: "$degreesToRadians: ", Description: "角度转弧度"},
	{Display: "$radiansToDegrees", InsertText: "$radiansToDegrees: ", Description: "弧度转角度"},
	// Type
	{Display: "$type", InsertText: "$type: ", Description: "返回 BSON 类型"},
	{Display: "$isNumber", InsertText: "$isNumber: ", Description: "是否为数字"},
	{Display: "$convert", InsertText: "$convert: ", Description: "类型转换"},
	{Display: "$toBool", InsertText: "$toBool: ", Description: "转为布尔"},
	{Display: "$toDecimal", InsertText: "$toDecimal: ", Description: "转为 Decimal128"},
	{Display: "$toDouble", InsertText: "$toDouble: ", Description: "转为双精度"},
	{Display: "$toInt", InsertText: "$toInt: ", Description: "转为整数"},
	{Display: "$toLong", InsertText: "$toLong: ", Description: "转为长整数"},
	{Display: "$toObjectId", InsertText: "$toObjectId: ", Description: "转为 ObjectId"},
	{Display: "$toString", InsertText: "$toString: ", Description: "转为字符串"},
}

// Accumulators usable inside $group / $bucket output (MongoDB 4.2).
var accumulationOperators = []MongoKeyword{
	{Display: "$sum", InsertText: "$sum: ", Description: "求和"},
	{Display: "$avg", InsertText: "$avg: ", Description: "平均值"},
	{Display: "$min", InsertText: "$min: ", Description: "最小值"},
	{Display: "$max", InsertText: "$max: ", Description: "最大值"},
	{Display: "$first", InsertText: "$first: ", Description: "分组内第一个值"},
	{Display: "$last", InsertText: "$last: ", Description: "分组内最后一个值"},
	{Display: "$push", InsertText: "$push: ", Description: "收集为数组（含重复）"},
	{Display: "$addToSet", InsertText: "$addToSet: ", Description: "收集为数组（去重）"},
	{Display: "$stdDevPop", InsertText: "$stdDevPop: ", Description: "总体标准差"},
	{Display: "$stdDevSamp", InsertText: "$stdDevSamp: ", Description: "样本标准差"},
}

// Extra query operators not covered by the upstream keyword tables.
var extraQueryOperators = []MongoKeyword{
	{Display: "$options", InsertText: "$options: ", Description: "配合 $regex 的正则选项"},
	{Display: "$near", InsertText: "$near: ", Description: "匹配距离某点最近的文档"},
	{Display: "$nearSphere", InsertText: "$nearSphere: ", Description: "球面距离最近的文档"},
	{Display: "$geometry", InsertText: "$geometry: ", Description: "GeoJSON 几何对象"},
	{Display: "$maxDistance", InsertText: "$maxDistance: ", Description: "最大距离"},
	{Display: "$minDistance", InsertText: "$minDistance: ", Description: "最小距离"},
	{Display: "$box", InsertText: "$box: ", Description: "矩形范围"},
	{Display: "$center", InsertText: "$center: ", Description: "圆形范围"},
	{Display: "$centerSphere", InsertText: "$centerSphere: ", Description: "球面圆形范围"},
	{Display: "$polygon", InsertText: "$polygon: ", Description: "多边形范围"},
}

var queryLiteralKeywords = []MongoKeyword{
	{Display: "true", InsertText: "true", Description: "布尔真"},
	{Display: "false", InsertText: "false", Description: "布尔假"},
	{Display: "null", InsertText: "null", Description: "空值"},
}

var systemVariableKeywords = []MongoKeyword{
	{Display: "$$ROOT", InsertText: "$$ROOT", Description: "当前根文档"},
	{Display: "$$CURRENT", InsertText: "$$CURRENT", Description: "当前文档（默认）"},
	{Display: "$$NOW", InsertText: "$$NOW", Description: "当前时间"},
	{Display: "$$REMOVE", InsertText: "$$REMOVE", Description: "条件移除字段"},
	{Display: "$$DESCEND", InsertText: "$$DESCEND", Description: "$redact: 继续遍历子文档"},
	{Display: "$$PRUNE", InsertText: "$$PRUNE", Description: "$redact: 移除子文档"},
	{Display: "$$KEEP", InsertText: "$$KEEP", Description: "$redact: 保留子文档"},
}

var bsonTypeAliasKeywords = []MongoKeyword{
	{Display: "string", InsertText: "string"},
	{Display: "int", InsertText: "int"},
	{Display: "long", InsertText: "long"},
	{Display: "double", InsertText: "double"},
	{Display: "decimal", InsertText: "decimal"},
	{Display: "bool", InsertText: "bool"},
	{Display: "date", InsertText: "date"},
	{Display: "null", InsertText: "null"},
	{Display: "objectId", InsertText: "objectId"},
	{Display: "array", InsertText: "array"},
	{Display: "object", InsertText: "object"},
	{Display: "regex", InsertText: "regex"},
	{Display: "binData", InsertText: "binData"},
	{Display: "timestamp", InsertText: "timestamp"},
	{Display: "number", InsertText: "number"},
	{Display: "minKey", InsertText: "minKey"},
	{Display: "maxKey", InsertText: "maxKey"},
}

// Keys accepted inside particular stage documents.
var stageSpecKeys = map[string][]MongoKeyword{
	"$lookup": {
		{Display: "from", InsertText: "from: ", Description: "被连接集合名"},
		{Display: "localField", InsertText: "localField: ", Description: "本集合关联字段"},
		{Display: "foreignField", InsertText: "foreignField: ", Description: "外部集合关联字段"},
		{Display: "as", InsertText: "as: ", Description: "输出数组字段名"},
		{Display: "let", InsertText: "let: ", Description: "子管道变量"},
		{Display: "pipeline", InsertText: "pipeline: ", Description: "子聚合管道"},
	},
	"$graphLookup": {
		{Display: "from", InsertText: "from: ", Description: "被查询集合名"},
		{Display: "startWith", InsertText: "startWith: ", Description: "起始字段表达式"},
		{Display: "connectFromField", InsertText: "connectFromField: ", Description: "本集合连接字段"},
		{Display: "connectToField", InsertText: "connectToField: ", Description: "外部集合连接字段"},
		{Display: "as", InsertText: "as: ", Description: "输出数组字段名"},
		{Display: "maxDepth", InsertText: "maxDepth: ", Description: "最大递归深度"},
		{Display: "depthField", InsertText: "depthField: ", Description: "记录深度的输出字段"},
		{Display: "restrictSearchWithMatch", InsertText: "restrictSearchWithMatch: ", Description: "过滤条件"},
	},
	"$unwind": {
		{Display: "path", InsertText: "path: ", Description: "要展开的数组字段路径"},
		{Display: "includeArrayIndex", InsertText: "includeArrayIndex: ", Description: "输出数组下标的字段名"},
		{Display: "preserveNullAndEmptyArrays", InsertText: "preserveNullAndEmptyArrays: ", Description: "保留空数组/缺失文档"},
	},
	"$bucket": {
		{Display: "groupBy", InsertText: "groupBy: ", Description: "分组表达式"},
		{Display: "boundaries", InsertText: "boundaries: ", Description: "分桶边界"},
		{Display: "default", InsertText: "default: ", Description: "默认桶"},
		{Display: "output", InsertText: "output: ", Description: "输出聚合字段"},
	},
	"$bucketAuto": {
		{Display: "groupBy", InsertText: "groupBy: ", Description: "分组表达式"},
		{Display: "buckets", InsertText: "buckets: ", Description: "桶数量"},
		{Display: "output", InsertText: "output: ", Description: "输出聚合字段"},
		{Display: "granularity", InsertText: "granularity: ", Description: "首选数序列"},
	},
	"$geoNear": {
		{Display: "near", InsertText: "near: ", Description: "起点位置"},
		{Display: "distanceField", InsertText: "distanceField: ", Description: "距离输出字段"},
		{Display: "spherical", InsertText: "spherical: ", Description: "是否球面计算"},
		{Display: "maxDistance", InsertText: "maxDistance: ", Description: "最大距离"},
		{Display: "minDistance", InsertText: "minDistance: ", Description: "最小距离"},
		{Display: "query", InsertText: "query: ", Description: "附加查询条件"},
		{Display: "key", InsertText: "key: ", Description: "使用的地理索引字段"},
		{Display: "includeLocs", InsertText: "includeLocs: ", Description: "输出命中的位置字段"},
		{Display: "limit", InsertText: "limit: ", Description: "结果数量上限"},
	},
	"$merge": {
		{Display: "into", InsertText: "into: ", Description: "目标集合"},
		{Display: "on", InsertText: "on: ", Description: "匹配字段"},
		{Display: "whenMatched", InsertText: "whenMatched: ", Description: "匹配时行为"},
		{Display: "whenNotMatched", InsertText: "whenNotMatched: ", Description: "未匹配时行为"},
		{Display: "let", InsertText: "let: ", Description: "变量"},
	},
	"$replaceRoot": {
		{Display: "newRoot", InsertText: "newRoot: ", Description: "新的根文档表达式"},
	},
	"$sample": {
		{Display: "size", InsertText: "size: ", Description: "随机抽取数量"},
	},
}

// Argument keys for operators whose value is a fixed-shape document.
var operatorArgKeys = map[string][]MongoKeyword{
	"$cond": {
		{Display: "if", InsertText: "if: ", Description: "条件表达式"},
		{Display: "then", InsertText: "then: ", Description: "条件为真时的值"},
		{Display: "else", InsertText: "else: ", Description: "条件为假时的值"},
	},
	"$switch": {
		{Display: "branches", InsertText: "branches: ", Description: "分支数组 (case/then)"},
		{Display: "default", InsertText: "default: ", Description: "默认分支"},
	},
	"branches": {
		{Display: "case", InsertText: "case: ", Description: "分支条件"},
		{Display: "then", InsertText: "then: ", Description: "分支结果"},
	},
	"$map": {
		{Display: "input", InsertText: "input: ", Description: "输入数组"},
		{Display: "as", InsertText: "as: ", Description: "元素变量名"},
		{Display: "in", InsertText: "in: ", Description: "映射表达式"},
	},
	"$filter": {
		{Display: "input", InsertText: "input: ", Description: "输入数组"},
		{Display: "as", InsertText: "as: ", Description: "元素变量名"},
		{Display: "cond", InsertText: "cond: ", Description: "保留条件"},
	},
	"$reduce": {
		{Display: "input", InsertText: "input: ", Description: "输入数组"},
		{Display: "initialValue", InsertText: "initialValue: ", Description: "初始值"},
		{Display: "in", InsertText: "in: ", Description: "归约表达式"},
	},
	"$let": {
		{Display: "vars", InsertText: "vars: ", Description: "变量定义"},
		{Display: "in", InsertText: "in: ", Description: "表达式"},
	},
	"$dateToString": {
		{Display: "date", InsertText: "date: ", Description: "日期表达式"},
		{Display: "format", InsertText: "format: ", Description: "格式字符串"},
		{Display: "timezone", InsertText: "timezone: ", Description: "时区"},
		{Display: "onNull", InsertText: "onNull: ", Description: "为空时的值"},
	},
	"$dateFromString": {
		{Display: "dateString", InsertText: "dateString: ", Description: "日期字符串"},
		{Display: "format", InsertText: "format: ", Description: "格式字符串"},
		{Display: "timezone", InsertText: "timezone: ", Description: "时区"},
		{Display: "onError", InsertText: "onError: ", Description: "解析失败时的值"},
		{Display: "onNull", InsertText: "onNull: ", Description: "为空时的值"},
	},
	"$dateFromParts": {
		{Display: "year", InsertText: "year: "},
		{Display: "month", InsertText: "month: "},
		{Display: "day", InsertText: "day: "},
		{Display: "hour", InsertText: "hour: "},
		{Display: "minute", InsertText: "minute: "},
		{Display: "second", InsertText: "second: "},
		{Display: "millisecond", InsertText: "millisecond: "},
		{Display: "timezone", InsertText: "timezone: "},
		{Display: "isoWeekYear", InsertText: "isoWeekYear: "},
		{Display: "isoWeek", InsertText: "isoWeek: "},
		{Display: "isoDayOfWeek", InsertText: "isoDayOfWeek: "},
	},
	"$dateToParts": {
		{Display: "date", InsertText: "date: ", Description: "日期表达式"},
		{Display: "timezone", InsertText: "timezone: ", Description: "时区"},
		{Display: "iso8601", InsertText: "iso8601: ", Description: "使用 ISO 周日期"},
	},
	"$convert": {
		{Display: "input", InsertText: "input: ", Description: "输入值"},
		{Display: "to", InsertText: "to: ", Description: "目标类型"},
		{Display: "onError", InsertText: "onError: ", Description: "转换失败时的值"},
		{Display: "onNull", InsertText: "onNull: ", Description: "为空时的值"},
	},
	"$regexMatch": {
		{Display: "input", InsertText: "input: ", Description: "输入字符串"},
		{Display: "regex", InsertText: "regex: ", Description: "正则表达式"},
		{Display: "options", InsertText: "options: ", Description: "正则选项"},
	},
	"$regexFind": {
		{Display: "input", InsertText: "input: ", Description: "输入字符串"},
		{Display: "regex", InsertText: "regex: ", Description: "正则表达式"},
		{Display: "options", InsertText: "options: ", Description: "正则选项"},
	},
	"$regexFindAll": {
		{Display: "input", InsertText: "input: ", Description: "输入字符串"},
		{Display: "regex", InsertText: "regex: ", Description: "正则表达式"},
		{Display: "options", InsertText: "options: ", Description: "正则选项"},
	},
	"$arrayElemAt": {
		{Display: "array", InsertText: "array: ", Description: "数组表达式"},
		{Display: "idx", InsertText: "idx: ", Description: "下标"},
	},
	"$indexOfArray": {
		{Display: "array", InsertText: "array: ", Description: "数组表达式"},
		{Display: "search", InsertText: "search: ", Description: "要查找的值"},
		{Display: "start", InsertText: "start: ", Description: "起始下标"},
		{Display: "end", InsertText: "end: ", Description: "结束下标"},
	},
	"$slice": {
		{Display: "array", InsertText: "array: ", Description: "数组表达式"},
		{Display: "position", InsertText: "position: ", Description: "起始位置"},
		{Display: "n", InsertText: "n: ", Description: "元素数量"},
	},
	"$zip": {
		{Display: "inputs", InsertText: "inputs: ", Description: "输入数组列表"},
		{Display: "useLongestLength", InsertText: "useLongestLength: ", Description: "按最长数组对齐"},
		{Display: "defaults", InsertText: "defaults: ", Description: "缺失元素默认值"},
	},
	"$range": {
		{Display: "start", InsertText: "start: ", Description: "起始值"},
		{Display: "end", InsertText: "end: ", Description: "结束值（不含）"},
		{Display: "step", InsertText: "step: ", Description: "步长"},
	},
	"$getField": {
		{Display: "field", InsertText: "field: ", Description: "字段名"},
		{Display: "input", InsertText: "input: ", Description: "输入对象"},
	},
}

func getAggregationExpressionOperators() []MongoKeyword {
	return aggregationExpressionOperators
}

func getAccumulationOperators() []MongoKeyword {
	return accumulationOperators
}
