package encoding

import "encoding/json"

func EncodeJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "    ")
}

// ToTree turns a value into the tree that its JSON describes.
func ToTree(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var tree map[string]any
	err = json.Unmarshal(data, &tree)
	return tree, err
}
