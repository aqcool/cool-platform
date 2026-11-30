package encoding

import (
	stdjson "encoding/json"

	kratosEncoding "github.com/go-kratos/kratos/v3/encoding"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// RegisterProtoJSONCodec 注册一个使用 protojson 的 JSON codec，
// 设置 UseProtoNames=true 以保持 snake_case 字段名（兼容 v2 行为）。
// 覆盖 kratos v3 默认的标准 encoding/json codec。
func RegisterProtoJSONCodec() {
	kratosEncoding.RegisterCodec(protoJSONCodec{})
}

type protoJSONCodec struct{}

func (protoJSONCodec) Marshal(v any) ([]byte, error) {
	if m, ok := v.(proto.Message); ok {
		return protojson.MarshalOptions{UseProtoNames: true}.Marshal(m)
	}
	return stdjson.Marshal(v)
}

func (protoJSONCodec) Unmarshal(data []byte, v any) error {
	if m, ok := v.(proto.Message); ok {
		return protojson.UnmarshalOptions{}.Unmarshal(data, m)
	}
	return stdjson.Unmarshal(data, v)
}

func (protoJSONCodec) Name() string { return "json" }
