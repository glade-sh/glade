import { LightningElement } from 'lwc';

// The legacy if:true directive stays valid at both sides of the 57.0
// conditional-directive boundary; this control records that the old path
// keeps compiling when the new directives are rejected.
export default class Legacy56 extends LightningElement {
    show = true;
}
