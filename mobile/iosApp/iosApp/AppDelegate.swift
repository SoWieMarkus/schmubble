import Shared
import UIKit

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
    var window: UIWindow?

    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil
    ) -> Bool {
        let window = UIWindow(frame: UIScreen.main.bounds)
        window.rootViewController = ComposeHostController()
        window.makeKeyAndVisible()
        self.window = window
        return true
    }
}

/**
 * Hosts the shared Compose UI. The app can have another theme than the
 * system, so the status bar follows the theme the UI reports.
 */
final class ComposeHostController: UIViewController {
    private var dark = false

    override var preferredStatusBarStyle: UIStatusBarStyle {
        dark ? .lightContent : .darkContent
    }

    override func viewDidLoad() {
        super.viewDidLoad()
        let compose = MainViewControllerKt.MainViewController { [weak self] dark in
            guard let self else { return }
            self.dark = dark.boolValue
            self.setNeedsStatusBarAppearanceUpdate()
        }
        addChild(compose)
        compose.view.frame = view.bounds
        compose.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(compose.view)
        compose.didMove(toParent: self)
    }
}
