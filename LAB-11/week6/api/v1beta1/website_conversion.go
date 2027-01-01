/*
v1beta1 is the conversion HUB – KL University (Week 6).
Every other version converts to and from this one, so N versions need only N-1 converters.
*/

package v1beta1

// Hub marks this type as the conversion hub (an empty method is enough).
func (*Website) Hub() {}
