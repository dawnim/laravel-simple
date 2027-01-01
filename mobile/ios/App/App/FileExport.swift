import Capacitor
import Photos
import UIKit

@objc(FileExport)
final class FileExport: CAPPlugin, CAPBridgedPlugin, UIDocumentPickerDelegate {
    let identifier = "FileExport"
    let jsName = "FileExport"
    let pluginMethods: [CAPPluginMethod] = [CAPPluginMethod(name: "save", returnType: CAPPluginReturnPromise)]
    private var pending: CAPPluginCall?

    @objc func save(_ call: CAPPluginCall) {
        guard let id = call.getString("id"), UUID(uuidString: id) != nil,
              let name = call.getString("name"), (name as NSString).lastPathComponent == name,
              name != ".", name != ".." else {
            return call.reject("Invalid file")
        }
        let dir = URL.cachesDirectory.appendingPathComponent("tealisle-export-" + id)
        let source = dir.appendingPathComponent("data")
        let url = dir.appendingPathComponent(name)
        do {
            if url != source { try FileManager.default.moveItem(at: source, to: url) }
        } catch {
            return call.reject("File export failed", nil, error)
        }
        if call.getBool("album") == true {
            PHPhotoLibrary.requestAuthorization(for: .addOnly) { status in
                guard status == .authorized else { return call.reject("Photos permission denied") }
                PHPhotoLibrary.shared().performChanges {
                    PHAssetCreationRequest.forAsset().addResource(with: .photo, fileURL: url, options: nil)
                } completionHandler: { saved, error in
                    if saved { call.resolve(["saved": true]) }
                    else { call.reject("Image export failed", nil, error) }
                }
            }
            return
        }

        DispatchQueue.main.async {
            guard self.pending == nil, let controller = self.bridge?.viewController,
                  controller.presentedViewController == nil else { return call.reject("File picker unavailable") }
            self.pending = call
            let picker = UIDocumentPickerViewController(forExporting: [url], asCopy: true)
            picker.delegate = self
            controller.present(picker, animated: true)
        }
    }

    func documentPickerWasCancelled(_ controller: UIDocumentPickerViewController) {
        documentPicker(controller, didPickDocumentsAt: [])
    }

    func documentPicker(_ controller: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) {
        pending?.resolve(["saved": !urls.isEmpty])
        pending = nil
    }
}
