// Package caret находит текстовый курсор в активном приложении через Accessibility.
package caret

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	encodingUTF8 = 0x08000100
	valueCGRect  = 3
)

// Rect в экранных координатах, начало сверху слева.
type Rect struct{ X, Y, W, H float64 }

var (
	systemWide func() uintptr
	setTimeout func(element uintptr, seconds float32) int32
	copyAttr   func(element, attr uintptr, value *uintptr) int32
	copyParam  func(element, attr, param uintptr, value *uintptr) int32
	getValue   func(value uintptr, kind uint32, out unsafe.Pointer) bool
	newString  func(alloc uintptr, s string, encoding uint32) uintptr
	release    func(ref uintptr)
	equal      func(a, b uintptr) bool
	getPID     func(element uintptr, pid *int32) int32

	loadOnce                                                                     sync.Once
	loadErr                                                                      error
	system                                                                       uintptr
	attrFocused, attrRange, attrBoundsFor                                        uintptr
	attrRole, attrSubrole, roleTextField, roleTextArea, roleComboBox, roleSecure uintptr
)

func load() {
	ax, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	purego.RegisterLibFunc(&systemWide, ax, "AXUIElementCreateSystemWide")
	purego.RegisterLibFunc(&setTimeout, ax, "AXUIElementSetMessagingTimeout")
	purego.RegisterLibFunc(&copyAttr, ax, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&copyParam, ax, "AXUIElementCopyParameterizedAttributeValue")
	purego.RegisterLibFunc(&getValue, ax, "AXValueGetValue")
	purego.RegisterLibFunc(&newString, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, cf, "CFRelease")
	purego.RegisterLibFunc(&equal, cf, "CFEqual")
	purego.RegisterLibFunc(&getPID, ax, "AXUIElementGetPid")

	system = systemWide()
	// Зависшее чужое приложение не должно тормозить запись.
	setTimeout(system, 0.2)
	attrFocused = newString(0, "AXFocusedUIElement", encodingUTF8)
	attrRange = newString(0, "AXSelectedTextRange", encodingUTF8)
	attrBoundsFor = newString(0, "AXBoundsForRange", encodingUTF8)
	attrRole = newString(0, "AXRole", encodingUTF8)
	attrSubrole = newString(0, "AXSubrole", encodingUTF8)
	roleTextField = newString(0, "AXTextField", encodingUTF8)
	roleTextArea = newString(0, "AXTextArea", encodingUTF8)
	roleComboBox = newString(0, "AXComboBox", encodingUTF8)
	roleSecure = newString(0, "AXSecureTextField", encodingUTF8)
}

// Find возвращает положение текстового курсора. ok=false, если приложение его не отдаёт.
func Find() (r Rect, ok bool) {
	loadOnce.Do(load)
	if loadErr != nil {
		return r, false
	}
	var element, textRange, bounds uintptr
	if copyAttr(system, attrFocused, &element) != 0 {
		return r, false
	}
	defer release(element)
	if copyAttr(element, attrRange, &textRange) != 0 {
		return r, false
	}
	defer release(textRange)
	if copyParam(element, attrBoundsFor, textRange, &bounds) != 0 {
		return r, false
	}
	defer release(bounds)
	// Некоторые приложения отвечают пустым прямоугольником.
	if !getValue(bounds, valueCGRect, unsafe.Pointer(&r)) || r.H <= 0 {
		return r, false
	}
	return r, true
}

// Target retains only the original AX element identity and PID, not its contents.
type Target struct {
	element uintptr
	PID     int32
}

var ErrSecure = errors.New("secure password field; recording disabled")

func focused() uintptr {
	loadOnce.Do(load)
	if loadErr != nil || system == 0 {
		return 0
	}
	var e uintptr
	if copyAttr(system, attrFocused, &e) != 0 {
		return 0
	}
	return e
}
func classify(e uintptr) (bool, bool) {
	if e == 0 {
		return false, false
	}
	var role, sub uintptr
	if copyAttr(e, attrRole, &role) != 0 || role == 0 {
		return false, false
	}
	defer release(role)
	if equal(role, roleSecure) {
		return false, true
	}
	rc := copyAttr(e, attrSubrole, &sub)
	if rc == 0 && sub != 0 {
		defer release(sub)
		if equal(sub, roleSecure) {
			return false, true
		}
	} else if rc != -25205 && rc != -25212 {
		return false, false
	}
	return equal(role, roleTextField) || equal(role, roleTextArea) || equal(role, roleComboBox), false
}
func Capture() (*Target, error) {
	e := focused()
	if e == 0 {
		return nil, nil
	}
	ok, secure := classify(e)
	if secure {
		release(e)
		return nil, ErrSecure
	}
	var pid int32
	if !ok || getPID(e, &pid) != 0 || pid <= 0 {
		release(e)
		return nil, nil
	}
	return &Target{element: e, PID: pid}, nil
}
func (t *Target) Valid() bool {
	if t == nil || t.element == 0 {
		return false
	}
	e := focused()
	if e == 0 {
		return false
	}
	defer release(e)
	var pid int32
	ok, secure := classify(e)
	return ok && !secure && getPID(e, &pid) == 0 && pid == t.PID && equal(e, t.element)
}
func (t *Target) Close() {
	if t != nil && t.element != 0 {
		release(t.element)
		t.element = 0
	}
}
