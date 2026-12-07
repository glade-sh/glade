import { LightningElement } from 'lwc';

// G-58-59-02: invalid HTML diagnostics become errors at LWC API 59. The
// template nests <span> inside <div> without closing the div. Identical
// source is saved at bundle API 58.0 and 59.0.
export default class Ih59 extends LightningElement {}
