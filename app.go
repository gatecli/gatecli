package gatecli

import (
	apppkg "github.com/gatecli/gatecli/app"
	errorpkg "github.com/gatecli/gatecli/gerror"
)

type (
	Code                = errorpkg.Code
	Error               = errorpkg.Error
	HandlerConfig       = apppkg.HandlerConfig
	Config              = apppkg.Config
	MessageEnvelope     = apppkg.MessageEnvelope
	WatchEvent          = apppkg.WatchEvent
	WatchOptions        = apppkg.WatchOptions
	SendRequest         = apppkg.SendRequest
	SendResult          = apppkg.SendResult
	MediaCreateRequest  = apppkg.MediaCreateRequest
	MediaCreateResult   = apppkg.MediaCreateResult
	Service             = apppkg.Service
	ConfigurableService = apppkg.ConfigurableService
	HookProvider        = apppkg.HookProvider
	CommandProvider     = apppkg.CommandProvider
	MessageStore        = apppkg.MessageStore
	MediaStore          = apppkg.MediaStore
	App                 = apppkg.App
	Paths               = apppkg.Paths
)

const (
	CodeInvalidArgument Code = errorpkg.CodeInvalidArgument
	CodeInvalidConfig   Code = errorpkg.CodeInvalidConfig
	CodeInvalidMessage  Code = errorpkg.CodeInvalidMessage
	CodeNotFound        Code = errorpkg.CodeNotFound
	CodeConflict        Code = errorpkg.CodeConflict
	CodeIO              Code = errorpkg.CodeIO
	CodeParse           Code = errorpkg.CodeParse
	CodeStorage         Code = errorpkg.CodeStorage
	CodeInternal        Code = errorpkg.CodeInternal
)

var (
	IsCode      = errorpkg.IsCode
	WithCode    = errorpkg.WithCode
	WithOp      = errorpkg.WithOp
	WithMessage = errorpkg.WithMessage
)

func Create(service Service) (*App, error) {
	return apppkg.Create(service)
}
