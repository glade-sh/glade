import { LightningElement } from 'lwc';
import createCase from '@salesforce/apex/CaseStatusController.createCase';

export default class CaseStatus extends LightningElement {
  savedStatus;

  async handleClick() {
    this.savedStatus = await createCase();
  }
}
