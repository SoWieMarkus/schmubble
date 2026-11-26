package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.LocalIndication
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.LocalTextSelectionColors
import androidx.compose.foundation.text.selection.TextSelectionColors
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import org.jetbrains.compose.resources.Font
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.Premium
import sowiemark.us.schmubble.resources.Res
import sowiemark.us.schmubble.resources.bricolage_bold
import sowiemark.us.schmubble.resources.bricolage_medium
import sowiemark.us.schmubble.resources.bricolage_semibold
import sowiemark.us.schmubble.resources.fraunces_italic_medium
import sowiemark.us.schmubble.resources.fraunces_semibold
import sowiemark.us.schmubble.resources.inter_bold
import sowiemark.us.schmubble.resources.inter_medium
import sowiemark.us.schmubble.resources.inter_regular
import sowiemark.us.schmubble.resources.inter_semibold

/** The colors of the app, the same tokens as on the website (website/src/index.css). */
@Immutable
data class SchmubbleColors(
    val dark: Boolean,
    val bg: Color,
    val surface: Color,
    val surface2: Color,
    val surface3: Color,
    val line: Color,
    val lineStrong: Color,
    val fg: Color,
    val fgMuted: Color,
    val fgSubtle: Color,
    val primary: Color,
    val primaryHover: Color,
    val onPrimary: Color,
    val primaryInk: Color,
    val primarySoft: Color,
    val onPrimarySoft: Color,
    val danger: Color,
    val dangerSoft: Color,
    val online: Color,
    val scrim: Color,
    val tile: Color,
    val tileTop: Color,
    val tileEdge: Color,
    val tileInk: Color,
    val tileBack: Color,
    val tileBackEdge: Color,
    val board: Color,
    val cell: Color,
    val cellDl: Color,
    val cellTl: Color,
    val cellDw: Color,
    val cellTw: Color,
    val cellInk: Color,
    val shadow: Color,
) {
    val bronze get() = Color(0xFFC27A45)
    val silver get() = Color(0xFF9AA3AD)
    val gold get() = Color(0xFFE0A915)
    val champion get() = Color(0xFF8B5CF6)

    fun medal(medal: Medal): Color = when (medal) {
        Medal.None -> fgSubtle
        Medal.Bronze -> bronze
        Medal.Silver -> silver
        Medal.Gold -> gold
        Medal.Champion -> champion
    }

    fun premium(premium: Premium): Color = when (premium) {
        Premium.None -> cell
        Premium.Start, Premium.DoubleWord -> cellDw
        Premium.DoubleLetter -> cellDl
        Premium.TripleLetter -> cellTl
        Premium.TripleWord -> cellTw
        Premium.Hole -> Color.Transparent
    }

    /** The ink of a premium label; the strong colors get white. */
    fun premiumInk(premium: Premium): Color = when (premium) {
        Premium.TripleLetter, Premium.TripleWord -> Color.White.copy(alpha = 0.9f)
        else -> cellInk
    }
}

val LightColors = SchmubbleColors(
    dark = false,
    bg = Color(0xFFF5F0E6),
    surface = Color(0xFFFFFCF5),
    surface2 = Color(0xFFEFE8DA),
    surface3 = Color(0xFFE5DBC8),
    line = Color(0xFFE3D9C6),
    lineStrong = Color(0xFFCBBDA4),
    fg = Color(0xFF2B2620),
    fgMuted = Color(0xFF6B6155),
    fgSubtle = Color(0xFF978B7B),
    primary = Color(0xFF2F6F62),
    primaryHover = Color(0xFF245A4F),
    onPrimary = Color.White,
    primaryInk = Color(0xFF2F6F62),
    primarySoft = Color(0xFFD8E9E3),
    onPrimarySoft = Color(0xFF12382F),
    danger = Color(0xFFB3402E),
    dangerSoft = Color(0xFFF6DDD6),
    online = Color(0xFF3F9A5A),
    scrim = Color(0x731E1810),
    tile = Color(0xFFF3E3C3),
    tileTop = Color(0xFFF8ECD3),
    tileEdge = Color(0xFFCFB07A),
    tileInk = Color(0xFF3A2D1F),
    tileBack = Color(0xFF2F6F62),
    tileBackEdge = Color(0xFF1F4C43),
    board = Color(0xFFE6DAC3),
    cell = Color(0xFFF7F1E4),
    cellDl = Color(0xFFD3E5EC),
    cellTl = Color(0xFF86B4CB),
    cellDw = Color(0xFFF1D3C8),
    cellTw = Color(0xFFD98A70),
    cellInk = Color(0xFF5B5043),
    shadow = Color(0xFF281E0F),
)

val DarkColors = SchmubbleColors(
    dark = true,
    bg = Color(0xFF0F1C18),
    surface = Color(0xFF142520),
    surface2 = Color(0xFF1A2E28),
    surface3 = Color(0xFF213830),
    line = Color(0xFF233A33),
    lineStrong = Color(0xFF345148),
    fg = Color(0xFFEFE8DA),
    fgMuted = Color(0xFFB0BCB3),
    fgSubtle = Color(0xFF7D9188),
    primary = Color(0xFF2F6F62),
    primaryHover = Color(0xFF377F70),
    onPrimary = Color.White,
    primaryInk = Color(0xFF86CBB9),
    primarySoft = Color(0xFF1D4038),
    onPrimarySoft = Color(0xFFD3EEE6),
    danger = Color(0xFFF0A493),
    dangerSoft = Color(0xFF4A2620),
    online = Color(0xFF6FCF8A),
    scrim = Color(0xA6020A08),
    tile = Color(0xFFECD8AE),
    tileTop = Color(0xFFF4E5C3),
    tileEdge = Color(0xFFA9895A),
    tileInk = Color(0xFF2C2218),
    tileBack = Color(0xFF2F6F62),
    tileBackEdge = Color(0xFF1A443B),
    board = Color(0xFF1D3A32),
    cell = Color(0xFF17302A),
    cellDl = Color(0xFF24505A),
    cellTl = Color(0xFF3A7086),
    cellDw = Color(0xFF5A3B33),
    cellTw = Color(0xFF8E4D39),
    cellInk = Color(0xFFC4D0C7),
    shadow = Color(0xFF000000),
)

/** Text styles: Inter for text, Bricolage Grotesque for display, Fraunces for tiles. */
@Immutable
data class SchmubbleType(
    val body: TextStyle,
    val bodyStrong: TextStyle,
    val small: TextStyle,
    val caption: TextStyle,
    val label: TextStyle,
    val button: TextStyle,
    val overline: TextStyle,
    val pageTitle: TextStyle,
    val title: TextStyle,
    val heading: TextStyle,
    val score: TextStyle,
    val display: FontFamily,
    val sans: FontFamily,
    val tile: FontFamily,
    val tileItalic: FontFamily,
)

object Radii {
    val sm = 4.dp
    val md = 8.dp
    val lg = 12.dp
    val xl = 16.dp
    val sheet = 20.dp

    val Sm = RoundedCornerShape(sm)
    val Md = RoundedCornerShape(md)
    val Lg = RoundedCornerShape(lg)
    val Xl = RoundedCornerShape(xl)
}

/** Motion of the app: the easing curve of the website and a few springs. */
object Motion {
    val Ease = CubicBezierEasing(0.2f, 0.8f, 0.2f, 1f)
    const val Fast = 160
    const val Normal = 260
    const val Slow = 420

    /** Pages that slide over each other: a gentle start, so a slow first frame does not jump, and a long settle. */
    val PageEase = CubicBezierEasing(0.4f, 0f, 0.2f, 1f)
    const val Page = 360

    fun <T> tween(duration: Int = Normal, delay: Int = 0) = tween<T>(duration, delay, Ease)
    fun <T> bouncy() = spring<T>(dampingRatio = 0.6f, stiffness = Spring.StiffnessMediumLow)
    fun <T> snappy() = spring<T>(dampingRatio = Spring.DampingRatioNoBouncy, stiffness = Spring.StiffnessMedium)
    fun <T> gentle() = spring<T>(dampingRatio = 0.85f, stiffness = Spring.StiffnessLow)
}

internal val LocalColors = staticCompositionLocalOf { LightColors }
internal val LocalType = staticCompositionLocalOf<SchmubbleType> { error("SchmubbleTheme is missing") }

/** Access to the theme, like `Schmubble.colors.primary`. */
object Schmubble {
    val colors: SchmubbleColors
        @Composable @ReadOnlyComposable get() = LocalColors.current
    val type: SchmubbleType
        @Composable @ReadOnlyComposable get() = LocalType.current
}

@Composable
private fun type(): SchmubbleType {
    val sans = FontFamily(
        Font(Res.font.inter_regular, FontWeight.Normal),
        Font(Res.font.inter_medium, FontWeight.Medium),
        Font(Res.font.inter_semibold, FontWeight.SemiBold),
        Font(Res.font.inter_bold, FontWeight.Bold),
    )
    val display = FontFamily(
        Font(Res.font.bricolage_medium, FontWeight.Medium),
        Font(Res.font.bricolage_semibold, FontWeight.SemiBold),
        Font(Res.font.bricolage_bold, FontWeight.Bold),
    )
    val tile = FontFamily(Font(Res.font.fraunces_semibold, FontWeight.SemiBold))
    val tileItalic = FontFamily(Font(Res.font.fraunces_italic_medium, FontWeight.Medium, FontStyle.Italic))
    val trim = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.None)
    val base = TextStyle(fontFamily = sans, fontSize = 15.sp, lineHeight = 22.sp, lineHeightStyle = trim)
    return SchmubbleType(
        body = base,
        bodyStrong = base.copy(fontWeight = FontWeight.SemiBold),
        small = base.copy(fontSize = 13.sp, lineHeight = 18.sp),
        caption = base.copy(fontSize = 12.sp, lineHeight = 16.sp),
        label = base.copy(fontSize = 14.sp, lineHeight = 20.sp, fontWeight = FontWeight.Medium),
        button = base.copy(fontSize = 15.sp, lineHeight = 20.sp, fontWeight = FontWeight.Medium),
        overline = base.copy(fontSize = 13.sp, lineHeight = 18.sp, fontWeight = FontWeight.SemiBold, letterSpacing = 0.6.sp),
        pageTitle = base.copy(fontFamily = display, fontSize = 30.sp, lineHeight = 34.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.5).sp),
        title = base.copy(fontFamily = display, fontSize = 22.sp, lineHeight = 28.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.3).sp),
        heading = base.copy(fontFamily = display, fontSize = 18.sp, lineHeight = 24.sp, fontWeight = FontWeight.SemiBold),
        score = base.copy(fontFamily = display, fontSize = 18.sp, lineHeight = 22.sp, fontWeight = FontWeight.Bold),
        display = display,
        sans = sans,
        tile = tile,
        tileItalic = tileItalic,
    )
}

@Composable
fun SchmubbleTheme(dark: Boolean, content: @Composable () -> Unit) {
    val colors = if (dark) DarkColors else LightColors
    CompositionLocalProvider(
        LocalColors provides colors,
        LocalType provides type(),
        LocalIndication provides PressIndication,
        LocalTextSelectionColors provides TextSelectionColors(colors.primaryInk, colors.primaryInk.copy(alpha = 0.3f)),
        content = content,
    )
}
