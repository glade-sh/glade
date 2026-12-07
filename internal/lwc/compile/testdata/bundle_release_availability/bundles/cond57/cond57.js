import { LightningElement } from 'lwc';

// The lwc:if / lwc:elseif / lwc:else conditional directives were introduced
// at bundle API 57.0. Identical source is saved at bundle API 56.0 and
// 57.0; the deploy records which version admits the directives.
export default class Cond57 extends LightningElement {
    first = true;
    second = false;
}
