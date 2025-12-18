@echo off
REM Script to generate SQLC code on Windows
REM Make sure sqlc is installed: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

echo Generating SQLC code...
sqlc generate

if %ERRORLEVEL% EQU 0 (
    echo SQLC code generated successfully!
) else (
    echo Error generating SQLC code. Make sure sqlc is installed.
    exit /b 1
)

