import { LightningElement } from 'lwc';

// Render-leg probe for the LWC class-binding boundary (bundle API 62.0):
// identical template with string, array and object class expressions. The
// rendered class list per expression is the observation.
export default class RtGcb62 extends LightningElement {
    stringClasses = 'a b';
    arrayClasses = ['c', 'd'];
    objectClasses = { e: true, f: false, g: true };
}
