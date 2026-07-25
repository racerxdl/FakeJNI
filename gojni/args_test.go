package gojni

import "testing"

func TestCreateTypedMethodArgsFromString(t *testing.T) {
	tests := []struct {
		name       string
		descriptor string
		want       []ArgType
	}{
		{
			name:       "no arguments",
			descriptor: "()V",
		},
		{
			name:       "known reference types",
			descriptor: "(Ljava/lang/String;Ljava/lang/Object;)Ljava/lang/Object;",
			want:       []ArgType{ArgTypeJString, ArgTypeJObject},
		},
		{
			name:       "custom reference defaults to object",
			descriptor: "(Lexample/Value;)V",
			want:       []ArgType{ArgTypeJObject},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := createTypedMethodArgsFromString(tt.descriptor)
			if len(got) != len(tt.want) {
				t.Fatalf("parsed %d arguments, want %d", len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if got[i].ArgType != want {
					t.Errorf("argument %d type = %d, want %d", i, got[i].ArgType, want)
				}
			}
		})
	}
}
