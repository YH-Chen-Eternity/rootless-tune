@echo off
powershell -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File "C:\OEM\verify.ps1" > "C:\OEM\verify.out" 2>&1
if exist "Z:\verify-output" copy /Y "C:\OEM\verify.out" "Z:\verify-output\verify.out" >nul 2>&1
