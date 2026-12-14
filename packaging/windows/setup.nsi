; nexusql-setup.exe: installs NexusQL for this user only, so it needs no administrator.
; Built by build.sh, which passes VERSION, NUMERIC, EXE, LAUNCHER and OUT.
Unicode true
!include MUI2.nsh
!include LogicLib.nsh
!include WinMessages.nsh

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\NexusQL"

Name "NexusQL"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\NexusQL"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "NexusQL ${VERSION}"

VIProductVersion "${NUMERIC}.0"
VIAddVersionKey ProductName "NexusQL"
VIAddVersionKey ProductVersion "${VERSION}"
VIAddVersionKey FileVersion "${VERSION}"
VIAddVersionKey FileDescription "NexusQL setup"
VIAddVersionKey LegalCopyright "NexusQL"

!define MUI_ICON "nexusql.ico"
!define MUI_UNICON "nexusql.ico"
!define MUI_WELCOMEPAGE_TITLE "Install NexusQL ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "A local-first SQL data studio. It opens in your web browser and runs on this computer.$\r$\n$\r$\nThis adds NexusQL to the Start menu for your account, and the nexusql command to your terminal. Projects you have already saved are kept.$\r$\n$\r$\nClick Install to go on."
!define MUI_FINISHPAGE_TITLE "NexusQL is installed"
!define MUI_FINISHPAGE_TEXT "Open it from the Start menu. To stop it, choose Quit NexusQL in its menu."
!define MUI_FINISHPAGE_RUN "$INSTDIR\nexusql-launcher.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open NexusQL now"
!define MUI_FINISHPAGE_SHOWREADME ""
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Put an icon on the desktop"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION DesktopIcon
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE English

Function DesktopIcon
  CreateShortcut "$DESKTOP\NexusQL.lnk" "$INSTDIR\nexusql-launcher.exe" "" "$INSTDIR\nexusql.ico"
FunctionEnd

; Windows locks a running program: ask it to quit, then wait for the file to come free.
!macro StopRunning
  ${If} ${FileExists} "$INSTDIR\nexusql.exe"
    nsExec::Exec '"$INSTDIR\nexusql.exe" quit'
    Pop $0
    StrCpy $1 0
    ${Do}
      ClearErrors
      FileOpen $0 "$INSTDIR\nexusql.exe" a
      ${IfNot} ${Errors}
        FileClose $0
        ${ExitDo}
      ${EndIf}
      IntOp $1 $1 + 1
      ${If} $1 > 20
        StrCpy $1 0
        MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "NexusQL is still running. Close it, then choose Retry." /SD IDCANCEL IDRETRY +3
        SetErrorLevel 1
        Abort "NexusQL is still running."
      ${EndIf}
      Sleep 500
    ${Loop}
  ${EndIf}
!macroend

; New terminals read PATH again after this.
!macro TellWindows
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
!macroend

Section
  !insertmacro StopRunning
  SetOutPath "$INSTDIR"
  ClearErrors
  File "/oname=nexusql.exe" "${EXE}"
  File "/oname=nexusql-launcher.exe" "${LAUNCHER}"
  File nexusql.ico
  ${If} ${Errors}
    SetErrorLevel 1
    Abort "Could not write to $INSTDIR."
  ${EndIf}
  ; A copy from the zip may hold the port; the first start would open that one.
  nsExec::Exec '"$INSTDIR\nexusql.exe" quit'
  Pop $0
  CreateShortcut "$SMPROGRAMS\NexusQL.lnk" "$INSTDIR\nexusql-launcher.exe" "" "$INSTDIR\nexusql.ico"
  ExecWait '"$INSTDIR\nexusql-launcher.exe" -add-to-path "$INSTDIR"'
  !insertmacro TellWindows
  WriteUninstaller "$INSTDIR\uninstall.exe"
  ; No DisplayVersion: NexusQL updates itself, which would leave it behind.
  WriteRegStr HKCU "${UNINSTALL_KEY}" DisplayName "NexusQL"
  WriteRegStr HKCU "${UNINSTALL_KEY}" DisplayIcon "$INSTDIR\nexusql.ico"
  WriteRegStr HKCU "${UNINSTALL_KEY}" InstallLocation "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" URLInfoAbout "https://github.com/knnedy/nexusql"
  WriteRegStr HKCU "${UNINSTALL_KEY}" UninstallString '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" QuietUninstallString '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" NoModify 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" NoRepair 1
SectionEnd

Section Uninstall
  !insertmacro StopRunning
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Also delete your saved projects and their passwords?$\r$\n$\r$\nYour databases are not touched either way." /SD IDNO IDNO keep
    ExecWait '"$INSTDIR\nexusql-launcher.exe" -forget-projects' $0
    ${If} $0 <> 0
      MessageBox MB_OK|MB_ICONEXCLAMATION "Some saved projects or passwords could not be deleted. They are in $PROFILE\.nexusql and in Windows Credential Manager." /SD IDOK
    ${EndIf}
  keep:
  ExecWait '"$INSTDIR\nexusql-launcher.exe" -remove-from-path "$INSTDIR"'
  !insertmacro TellWindows
  ; Only what setup and updates put here, never the whole folder.
  Delete "$INSTDIR\nexusql.exe"
  Delete "$INSTDIR\nexusql.exe.old"
  Delete "$INSTDIR\nexusql-launcher.exe"
  Delete "$INSTDIR\nexusql.ico"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\NexusQL.lnk"
  Delete "$DESKTOP\NexusQL.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
