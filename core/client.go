package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"

type Client struct {
	Id 						int
	ClientId				string
	Name 					string
	Type					string // enum
	SecretHash				*string
	Description 			*string
	URIs					[]string
	GrantTypes 				[]string // []enum 
	ResponseTypes			[]*string // []enum
	AllowedScopes   		[]string
	TokenEndpointAuthMethod string // enum
	Active 					bool
	CreateAt				time.Time
	UpdateAt				time.Time
}