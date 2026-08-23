# Bug Reproduction

## What happens

A minimal zero-value configuration reaches the draft/publish path with a nil `Payload` map and panics instead of returning a normal error.

## How to trigger it

Call `internal/configuration/application.Service.Draft` with a zero-value `domain.Config` after the normal validation path. The one-shot reproduction used by the diagnosis trajectory triggered the panic and then removed its temporary source file.

## Observed error

`panic: assignment to entry in nil map`

The stack points to `internal/configuration/application/service.go` where the draft path writes the `drafted` payload entry.
