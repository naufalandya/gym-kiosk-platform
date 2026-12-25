package id.gymops.kiosk

import android.app.Activity
import android.app.ActivityManager
import android.app.AlertDialog
import android.app.admin.DevicePolicyManager
import android.content.Context
import android.graphics.Color
import android.graphics.Typeface
import android.os.Build
import android.os.Bundle
import android.text.InputType
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.Space
import android.widget.TextView
import id.gymops.kiosk.access.HttpAccessGateway
import id.gymops.kiosk.scanner.MockFingerprintScanner

class MainActivity : Activity() {
    private lateinit var mockScanner: MockFingerprintScanner
    private lateinit var controller: KioskController

    private lateinit var statusPill: TextView
    private lateinit var icon: TextView
    private lateinit var title: TextView
    private lateinit var description: TextView
    private lateinit var detail: TextView
    private lateinit var primaryButton: Button
	private lateinit var fallbackButton: Button
    private lateinit var scenarioRow: LinearLayout

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        tryStartManagedLockTask()

        setContentView(createContentView())

        mockScanner = MockFingerprintScanner()
        controller = KioskController(
            scanner = mockScanner,
            accessGateway = HttpAccessGateway(
                context = this,
                apiBaseUrl = BuildConfig.API_BASE_URL,
                deviceToken = BuildConfig.DEVICE_TOKEN,
            ),
            deviceId = BuildConfig.DEVICE_ID,
            branchId = BuildConfig.BRANCH_ID,
        )
        controller.onStateChanged = ::render
        controller.start()
    }

    private fun createContentView(): View {
        val horizontalPadding = dp(28)
        val topPadding = dp(24)
        val bottomPadding = dp(20)
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(horizontalPadding, topPadding, horizontalPadding, bottomPadding)
            setBackgroundColor(color(R.color.gymops_background))
            setOnApplyWindowInsetsListener { view, insets ->
                val bars = systemBarInsets(insets)
                view.setPadding(
                    horizontalPadding + bars.left,
                    topPadding + bars.top,
                    horizontalPadding + bars.right,
                    bottomPadding + bars.bottom,
                )
                insets
            }
        }
        root.requestApplyInsets()

        val brand = TextView(this).apply {
            setText(R.string.brand_name)
            setTextColor(color(R.color.gymops_primary))
            textSize = 18f
            typeface = Typeface.DEFAULT_BOLD
            letterSpacing = 0.14f
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        root.addView(brand, matchWrap())

        val branch = TextView(this).apply {
            setText(R.string.branch_name)
            setTextColor(color(R.color.gymops_muted))
            textSize = 15f
            gravity = Gravity.CENTER
        }
        root.addView(branch, matchWrap(top = 4))

        statusPill = TextView(this).apply {
            setText(R.string.status_preparing)
            setTextColor(color(R.color.gymops_primary))
            setBackgroundColor(Color.parseColor("#DDEFE8"))
            setPadding(dp(16), dp(8), dp(16), dp(8))
            textSize = 13f
            typeface = Typeface.DEFAULT_BOLD
            gravity = Gravity.CENTER
        }
        root.addView(statusPill, wrapWrap(top = 34))

        icon = TextView(this).apply {
            text = "◎"
            textSize = 88f
            gravity = Gravity.CENTER
            setTextColor(color(R.color.gymops_primary))
            contentDescription = "Status fingerprint"
        }
        root.addView(icon, matchWrap(top = 16))

        title = TextView(this).apply {
            textSize = 31f
            typeface = Typeface.DEFAULT_BOLD
            setTextColor(color(R.color.gymops_text))
            gravity = Gravity.CENTER
            setLineSpacing(0f, 1.08f)
            accessibilityLiveRegion = View.ACCESSIBILITY_LIVE_REGION_POLITE
        }
        root.addView(title, matchWrap(top = 10))

        description = TextView(this).apply {
            textSize = 18f
            setTextColor(color(R.color.gymops_muted))
            gravity = Gravity.CENTER
            setLineSpacing(0f, 1.18f)
        }
        root.addView(description, matchWrap(top = 12))

        detail = TextView(this).apply {
            textSize = 14f
            setTextColor(color(R.color.gymops_muted))
            gravity = Gravity.CENTER
        }
        root.addView(detail, matchWrap(top = 10))

        root.addView(Space(this), LinearLayout.LayoutParams(1, 0, 1f))

        primaryButton = Button(this).apply {
            setText(R.string.action_start_scan)
            textSize = 18f
            isAllCaps = false
            minHeight = dp(58)
            setTextColor(color(R.color.gymops_on_primary))
            setBackgroundColor(color(R.color.gymops_primary))
            setOnClickListener { controller.scan() }
        }
        root.addView(primaryButton, matchWrap(bottom = 12))

        fallbackButton = Button(this).apply {
            setText(R.string.action_use_access_code)
            textSize = 16f
            isAllCaps = false
            minHeight = dp(52)
            setOnClickListener { showFallbackDialog() }
        }
        root.addView(fallbackButton, matchWrap(bottom = 12))

        scenarioRow = createScenarioControls()
        root.addView(scenarioRow, matchWrap(bottom = 14))

        val privacy = TextView(this).apply {
            setText(R.string.privacy_note)
            textSize = 12f
            gravity = Gravity.CENTER
            setTextColor(color(R.color.gymops_muted))
        }
        root.addView(privacy, matchWrap())

        return root
    }

    private fun createScenarioControls(): LinearLayout = LinearLayout(this).apply {
        orientation = LinearLayout.HORIZONTAL
        gravity = Gravity.CENTER
        contentDescription = "Kontrol simulasi khusus build debug"
        addScenarioButton("Aktif", MockFingerprintScanner.Scenario.GRANTED)
        addScenarioButton("Expired", MockFingerprintScanner.Scenario.ACCESS_DENIED)
        addScenarioButton("Gagal", MockFingerprintScanner.Scenario.NO_MATCH)
    }

    private fun LinearLayout.addScenarioButton(
        label: String,
        scenario: MockFingerprintScanner.Scenario,
    ) {
        addView(Button(this@MainActivity).apply {
            text = label
            textSize = 12f
            isAllCaps = false
            minHeight = dp(48)
            setOnClickListener {
                mockScanner.nextScenario = scenario
                controller.reset()
            }
        }, LinearLayout.LayoutParams(0, dp(48), 1f).apply {
            marginStart = dp(3)
            marginEnd = dp(3)
        })
    }

    private fun render(state: KioskState) {
        val presentation = state.toPresentation()
        statusPill.text = presentation.status
        statusPill.setTextColor(presentation.accent)
        icon.text = presentation.icon
        icon.setTextColor(presentation.accent)
        title.text = presentation.title
        description.text = presentation.description
        detail.text = presentation.detail
        detail.visibility = if (presentation.detail.isBlank()) View.GONE else View.VISIBLE
        primaryButton.text = presentation.buttonLabel
        primaryButton.isEnabled = presentation.canScan
        primaryButton.alpha = if (presentation.canScan) 1f else 0.55f
        fallbackButton.isEnabled = presentation.canScan
        fallbackButton.alpha = if (presentation.canScan) 1f else 0.55f
        scenarioRow.visibility = if (BuildConfig.DEBUG) View.VISIBLE else View.GONE
    }

	private fun showFallbackDialog() {
		val input = EditText(this).apply {
			hint = "Kode dari front desk"
			inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_CAP_CHARACTERS
			isSingleLine = true
			contentDescription = "Kode akses sementara"
		}
		val dialog = AlertDialog.Builder(this)
			.setTitle("Kode akses sementara")
			.setMessage("Masukkan kode sekali pakai yang diberikan front desk.")
			.setView(input)
			.setNegativeButton("Batal", null)
			.setPositiveButton("Verifikasi", null)
			.create()
		dialog.setOnShowListener {
			dialog.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener {
				val code = input.text.toString().trim()
				if (code.isEmpty()) {
					input.error = "Kode wajib diisi"
				} else {
					dialog.dismiss()
					controller.useFallbackCode(code)
				}
			}
		}
		dialog.show()
	}

    private fun KioskState.toPresentation(): Presentation = when (this) {
        is KioskState.Starting -> Presentation(
            "MENYIAPKAN", "◌", "Mohon tunggu", message, "", "Memuat…", false,
            color(R.color.gymops_primary),
        )
        is KioskState.Ready -> Presentation(
            "SIAP", "◎", "Check-in fingerprint", instruction, deviceName, "Mulai scan", true,
            color(R.color.gymops_primary),
        )
        is KioskState.Scanning -> Presentation(
            "MEMBACA", "◉", "Jangan angkat jari", message, "", "Sedang membaca…", false,
            color(R.color.gymops_primary),
        )
        is KioskState.Evaluating -> Presentation(
            "MEMERIKSA", "◌", "Fingerprint dikenali", message, "", "Memeriksa akses…", false,
            color(R.color.gymops_primary),
        )
        is KioskState.Granted -> Presentation(
            "BERHASIL", "✓", "Selamat datang, $displayName", "Check-in berhasil", membershipLabel,
            "Selesai", false, color(R.color.gymops_success),
        )
        is KioskState.Denied -> Presentation(
            "BELUM BISA MASUK", "!", safeMessage, "Silakan hubungi front desk untuk dibantu.",
            "Kode bantuan: $supportCode", "Perlu bantuan", false, color(R.color.gymops_error),
        )
        is KioskState.Retry -> Presentation(
            "COBA LAGI", "↻", title, instruction, "", "Ulangi scan", true,
            color(R.color.gymops_warning),
        )
        is KioskState.Assistance -> Presentation(
            "PERLU BANTUAN", "?", title, instruction, "", "Coba lagi", true,
            color(R.color.gymops_error),
        )
    }

    private fun tryStartManagedLockTask() {
        val policy = getSystemService(Context.DEVICE_POLICY_SERVICE) as DevicePolicyManager
        if (policy.isLockTaskPermitted(packageName)) startLockTask()
    }

    override fun onDestroy() {
        controller.close()
        super.onDestroy()
    }

    private fun color(resource: Int): Int = getColor(resource)

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    @Suppress("DEPRECATION")
    private fun systemBarInsets(insets: android.view.WindowInsets): SystemBarInsets =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            val bars = insets.getInsets(android.view.WindowInsets.Type.systemBars())
            SystemBarInsets(bars.left, bars.top, bars.right, bars.bottom)
        } else {
            SystemBarInsets(
                insets.systemWindowInsetLeft,
                insets.systemWindowInsetTop,
                insets.systemWindowInsetRight,
                insets.systemWindowInsetBottom,
            )
        }

    private fun matchWrap(top: Int = 0, bottom: Int = 0) = LinearLayout.LayoutParams(
        LinearLayout.LayoutParams.MATCH_PARENT,
        LinearLayout.LayoutParams.WRAP_CONTENT,
    ).apply {
        topMargin = dp(top)
        bottomMargin = dp(bottom)
    }

    private fun wrapWrap(top: Int = 0) = LinearLayout.LayoutParams(
        LinearLayout.LayoutParams.WRAP_CONTENT,
        LinearLayout.LayoutParams.WRAP_CONTENT,
    ).apply { topMargin = dp(top) }

    private data class Presentation(
        val status: String,
        val icon: String,
        val title: String,
        val description: String,
        val detail: String,
        val buttonLabel: String,
        val canScan: Boolean,
        val accent: Int,
    )

    private data class SystemBarInsets(
        val left: Int,
        val top: Int,
        val right: Int,
        val bottom: Int,
    )
}
