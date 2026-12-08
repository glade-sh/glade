import { LightningElement } from 'lwc';

// Wave-3 capture fixture for ledger row G-61-62-04 (LWC class binding
// accepts arrays and objects, bundle API 62.0). Identical source is saved
// at bundle API 61.0 (gcbProbe61) and 62.0 (gcbProbe62); only the
// .js-meta.xml apiVersion differs. The observation is deploy/compile
// acceptance and the rendered class attribute per version - no expected
// answer is baked in.
export default class Gcb62 extends LightningElement {
    stringClasses = 'a b';
    arrayClasses = ['c', 'd'];
    objectClasses = { e: true, f: false, g: true };
}
