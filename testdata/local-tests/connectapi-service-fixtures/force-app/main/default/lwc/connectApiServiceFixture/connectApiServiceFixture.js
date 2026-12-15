import { LightningElement } from "lwc";
import renderPrompt from "@salesforce/apex/ServiceFixturePreview.renderPrompt";
import renderContent from "@salesforce/apex/ServiceFixturePreview.renderContent";

export default class ConnectApiServiceFixture extends LightningElement {
  language = "en";
  result;
  error;

  changeLanguage(event) {
    this.language = event.target.value;
  }

  async showPrompt() {
    await this.show(renderPrompt);
  }

  async showContent() {
    await this.show(renderContent);
  }

  async show(action) {
    this.result = undefined;
    this.error = undefined;
    try {
      this.result = await action({ language: this.language });
    } catch (error) {
      this.error = error.body?.message ?? error.message;
    }
  }
}
