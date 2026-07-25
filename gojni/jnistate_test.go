package gojni

import "testing"

func newIsolatedJNIState(t *testing.T) *JNIState {
	t.Helper()

	previous := fakeJniEnv
	state := newJNIState()
	fakeJniEnv = state
	t.Cleanup(func() {
		fakeJniEnv = previous
	})

	state.AddClass("fullyNullClass")
	class := state.AddClass("java/lang/Class")
	if _, exists := state.allocatedClassObjects[JObject(class.id)]; exists {
		t.Fatal("java/lang/Class must not allocate reflection metadata for itself")
	}

	return state
}

func TestJNIStateDispatchesRegisteredInstanceMethod(t *testing.T) {
	state := newIsolatedJNIState(t)
	class := state.AddClass("example/Greeter")
	class.AddMethod("echo", "(Ljava/lang/String;)Ljava/lang/String;", func(jni *JNIState, args JNIMethodArgs) JObject {
		if jni != state {
			t.Fatalf("handler received JNI state %p, want %p", jni, state)
		}
		if len(args) != 2 {
			t.Fatalf("handler received %d arguments, want receiver plus value", len(args))
		}
		if args[0].ArgType != ArgTypeJObject {
			t.Fatalf("receiver type = %d, want %d", args[0].ArgType, ArgTypeJObject)
		}
		value, err := jni.GetString(JString(args[1].IntValue))
		if err != nil {
			t.Fatalf("read string argument: %v", err)
		}
		result, err := jni.NewStringUTF("echo:" + value)
		if err != nil {
			t.Fatalf("allocate result string: %v", err)
		}
		return JObject(result)
	})

	classID, err := state.FindClass("example/Greeter")
	if err != nil {
		t.Fatalf("find class: %v", err)
	}
	methodID, err := state.GetMethodID(classID, "echo", "(Ljava/lang/String;)Ljava/lang/String;")
	if err != nil {
		t.Fatalf("find method: %v", err)
	}
	methodArgs := state.GetMethodIDArgs(classID, methodID)
	if len(methodArgs) != 1 || methodArgs[0].ArgType != ArgTypeJString {
		t.Fatalf("method argument metadata = %#v, want one string", methodArgs)
	}

	receiver := state.AllocObject(ArgTypeJObject, classID, nil)
	value, err := state.NewStringUTF("value")
	if err != nil {
		t.Fatalf("allocate argument string: %v", err)
	}
	result := state.CallObjectMethod(receiver, methodID, JNIMethodArgs{
		{ArgType: ArgTypeJObject, IntValue: uint64(receiver)},
		{ArgType: ArgTypeJString, IntValue: uint64(value)},
	})
	got, err := state.GetString(JString(result))
	if err != nil {
		t.Fatalf("read method result: %v", err)
	}
	if got != "echo:value" {
		t.Fatalf("method result = %q, want %q", got, "echo:value")
	}
}

func TestJNIStateStringOperations(t *testing.T) {
	state := newIsolatedJNIState(t)
	str, err := state.NewStringUTF("hello")
	if err != nil {
		t.Fatalf("allocate string: %v", err)
	}

	length, err := state.GetStringUTFLength(str)
	if err != nil {
		t.Fatalf("measure string: %v", err)
	}
	if length != 5 {
		t.Fatalf("string length = %d, want 5", length)
	}

	region, err := state.GetStringUTFRegion(str, 1, 3)
	if err != nil {
		t.Fatalf("read string region: %v", err)
	}
	if region != "ell" {
		t.Fatalf("string region = %q, want %q", region, "ell")
	}
}

func TestPopLocalFrameDeallocatesReferences(t *testing.T) {
	state := newIsolatedJNIState(t)
	state.PushLocalFrame(1)
	str, err := state.NewStringUTF("local")
	if err != nil {
		t.Fatalf("allocate string: %v", err)
	}
	state.AddToLocalFrame(JObject(str))

	state.PopLocalFrame(0)
	if _, err := state.GetString(str); err == nil {
		t.Fatal("local string remained accessible after its frame was popped")
	}
}

func TestGlobalReferenceSurvivesLocalFrame(t *testing.T) {
	state := newIsolatedJNIState(t)
	state.PushLocalFrame(1)
	local, err := state.NewStringUTF("global")
	if err != nil {
		t.Fatalf("allocate string: %v", err)
	}
	state.AddToLocalFrame(JObject(local))
	global := state.NewGlobalReference(JObject(local))

	state.PopLocalFrame(0)
	got, err := state.GetString(JString(global))
	if err != nil {
		t.Fatalf("global reference did not survive local frame: %v", err)
	}
	if got != "global" {
		t.Fatalf("global string = %q, want %q", got, "global")
	}

	state.DelGlobalReference(global)
	if _, err := state.GetString(JString(global)); err == nil {
		t.Fatal("global string remained accessible after both references were deleted")
	}
}

func TestPopLocalFramePromotesResult(t *testing.T) {
	state := newIsolatedJNIState(t)
	state.PushLocalFrame(1)
	state.PushLocalFrame(1)
	str, err := state.NewStringUTF("result")
	if err != nil {
		t.Fatalf("allocate string: %v", err)
	}
	state.AddToLocalFrame(JObject(str))

	state.PopLocalFrame(JObject(str))
	if len(state.localFrames[0].allocatedObjects) != 1 || state.localFrames[0].allocatedObjects[0] != JObject(str) {
		t.Fatalf("result was not promoted to the previous local frame: %#v", state.localFrames[0].allocatedObjects)
	}
	state.PopLocalFrame(0)
	if _, err := state.GetString(str); err == nil {
		t.Fatal("promoted result remained accessible after the outer frame was popped")
	}
}
