package organisations

import "errors"

var ErrOrganisationNotFound = errors.New("organisation not found")
var ErrOrganisationMemberNotFound = errors.New("organisation member not found")
