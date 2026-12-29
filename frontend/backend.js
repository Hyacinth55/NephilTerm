// Minimal adapter to the Wails v2 bridge injected by the desktop runtime.
export async function WaitForBridge(){
 const deadline=Date.now()+10000;
 while(Date.now()<deadline){if(typeof window.go?.main?.App?.GetState==="function"&&typeof window.runtime?.EventsOnMultiple==="function")return;await new Promise(r=>setTimeout(r,25));}
 throw Error("Desktop runtime / application bindings did not initialize");
}
const call = (name) => (...args) => window.go.main.App[name](...args);
export const GetState = call("GetState");
export const SaveSettings = call("SaveSettings");
export const SaveStore = call("SaveStore");
export const SetProfileSecret = call("SetProfileSecret");
export const ConnectProfile = call("ConnectProfile");
export const ConnectProfileWithSecret = call("ConnectProfileWithSecret");
export const ReconnectSession = call("ReconnectSession");
export const ReconnectSessionWithSecret = call("ReconnectSessionWithSecret");
export const AnswerSSHQuestion = call("AnswerSSHQuestion");
export const WriteTerminal = call("WriteTerminal");
export const ResizeTerminal = call("ResizeTerminal");
export const CloseSession = call("CloseSession");
export const StartLocal = call("StartLocal");
export const ExportConnectionsDialog = call("ExportConnectionsDialog");
export const PickImportFile = call("PickImportFile");
export const PreviewImportPath = call("PreviewImportPath");
export const ImportFromPath = call("ImportFromPath");
export const ImportConfirmedReplacement = call("ImportConfirmedReplacement");
export const SftpList = call("SftpList");
export const SftpDownload = call("SftpDownload");
export const SftpLocalList = call("SftpLocalList");
export const SftpPreviewTransfer = call("SftpPreviewTransfer");
export const SftpBatchTransfer = call("SftpBatchTransfer");
export const SftpUpload = call("SftpUpload");
export const SftpDownloadFolder = call("SftpDownloadFolder");
export const SftpUploadFolder = call("SftpUploadFolder");
export const PickFolder = call("PickFolder");
export const SftpDelete = call("SftpDelete");
export const SftpRename = call("SftpRename");
export const SftpChmod = call("SftpChmod");
export const PickOpenFile = call("PickOpenFile");
export const PickOpenFiles = call("PickOpenFiles");
export const PickSaveFile = call("PickSaveFile");
export const SaveTerminalOutput = call("SaveTerminalOutput");
export const PrivateKeyNeedsPassphrase = call("PrivateKeyNeedsPassphrase");
export const PickKeyFile = call("PickKeyFile");
export const PickLogFolder = call("PickLogFolder");
export const GetAppInfo = call("GetAppInfo");
export const OpenProjectRepository = call("OpenProjectRepository");
export const GetLicenseNotices = call("GetLicenseNotices");
export const TestProfileDraft = call("TestProfileDraft");
export const EventsOn = (name, callback) => window.runtime.EventsOnMultiple(name, callback, -1);
