import { LightningElement } from 'lwc';

// The plain admission probe for every "LWC API version X.0" release-note
// gate: no version-keyed syntax, so the only boundary is admission itself.
// The sweep rewrites this meta to every version of the window.
export default class Plain extends LightningElement {}
