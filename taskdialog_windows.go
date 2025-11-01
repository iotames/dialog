package dialog

import (
	"syscall"
	"unsafe"
)

// See https://learn.microsoft.com/en-us/windows/win32/controls/task-dialogs

// 1. 首先定义所需的类型和常量
// 正确的 Windows 常量定义
const (
	IDOK       = 1
	IDCANCEL   = 2
	IDABORT    = 3
	IDRETRY    = 4
	IDIGNORE   = 5
	IDYES      = 6
	IDNO       = 7
	IDCLOSE    = 8
	IDHELP     = 9
	IDTRYAGAIN = 10
	IDCONTINUE = 11
)

// 正确的 TASKDIALOG_BUTTON 结构体
type TASKDIALOG_BUTTON struct {
	NButtonID     int32
	PszButtonText *uint16
}

// 完整的 TASKDIALOGCONFIG 结构体（Windows 11 需要完整结构）
type TASKDIALOGCONFIG struct {
	CbSize                  uint32
	HwndParent              syscall.Handle
	HInstance               syscall.Handle
	DwFlags                 uint32
	DwCommonButtons         uint32
	PszWindowTitle          *uint16
	Union                   uintptr // 可以是 HMainIcon 或 PszMainIcon
	PszMainInstruction      *uint16
	PszContent              *uint16
	CButtons                uint32
	PButtons                *TASKDIALOG_BUTTON
	NDefaultButton          int32
	CRadioButtons           uint32
	PRadioButtons           *TASKDIALOG_BUTTON
	NDefaultRadioButton     int32
	PszVerificationText     *uint16
	PszExpandedInformation  *uint16
	PszExpandedControlText  *uint16
	PszCollapsedControlText *uint16
	HFooterIcon             syscall.Handle
	PszFooter               *uint16
	PfCallback              uintptr
	LpCallbackData          uintptr
	CxWidth                 uint32
}

// 2. 定义 TaskDialogIndirect 函数
var (
	comctl32DLL        = syscall.NewLazyDLL("comctl32.dll")
	taskDialogIndirect = comctl32DLL.NewProc("TaskDialogIndirect")
)

func TaskDialogIndirect(config *TASKDIALOGCONFIG) (button int, radioButton int, verificationFlag bool, err error) {
	var pnButton, pnRadioButton int32
	var pfVerificationFlagChecked bool

	config.CbSize = uint32(unsafe.Sizeof(*config))

	ret, _, err := taskDialogIndirect.Call(
		uintptr(unsafe.Pointer(config)),
		uintptr(unsafe.Pointer(&pnButton)),
		uintptr(unsafe.Pointer(&pnRadioButton)),
		uintptr(unsafe.Pointer(&pfVerificationFlagChecked)),
	)

	if ret != 0 {
		return 0, 0, false, err
	}

	return int(pnButton), int(pnRadioButton), pfVerificationFlagChecked, nil
}

// 3. 封装自定义确认框函数
func customConfirmBox(title, message, yesText, noText string) (bool, error) {
	// 转换字符串
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	messagePtr, _ := syscall.UTF16PtrFromString(message)
	yesPtr, _ := syscall.UTF16PtrFromString(yesText)
	noPtr, _ := syscall.UTF16PtrFromString(noText)

	// 创建按钮数组
	buttons := []TASKDIALOG_BUTTON{
		{IDYES, yesPtr},
		{IDNO, noPtr},
	}

	// 完整的配置结构
	config := TASKDIALOGCONFIG{
		CbSize:         uint32(unsafe.Sizeof(TASKDIALOGCONFIG{})),
		HwndParent:     0,
		PszWindowTitle: titlePtr,
		PszContent:     messagePtr,
		CButtons:       uint32(len(buttons)),
		PButtons:       &buttons[0],
		NDefaultButton: IDNO,
	}

	var pnButton, pnRadioButton int32
	var pfVerificationFlagChecked bool

	// 调用 TaskDialogIndirect
	// panic: Failed to find TaskDialogIndirect procedure in comctl32.dll: The specified procedure could not be found.
	//报错找不到 TaskDialogIndirect，可能是缺少清单文件
	ret, _, err := taskDialogIndirect.Call(
		uintptr(unsafe.Pointer(&config)),
		uintptr(unsafe.Pointer(&pnButton)),
		uintptr(unsafe.Pointer(&pnRadioButton)),
		uintptr(unsafe.Pointer(&pfVerificationFlagChecked)),
	)

	if ret != 0 {
		return false, err
	}

	return pnButton == IDYES, nil
}
