package com.example.ui.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.example.R
import com.example.data.model.BrandConfig

val DisplayFontFamily = FontFamily(
    Font(R.font.plus_jakarta_sans, FontWeight.SemiBold),
    Font(R.font.plus_jakarta_sans, FontWeight.Bold),
    Font(R.font.plus_jakarta_sans, FontWeight.ExtraBold)
)

val BodyFontFamily = FontFamily(
    Font(R.font.inter, FontWeight.Normal),
    Font(R.font.inter, FontWeight.Medium),
    Font(R.font.inter, FontWeight.SemiBold)
)

val MonoFontFamily = FontFamily(
    Font(R.font.jetbrains_mono, FontWeight.Medium),
    Font(R.font.jetbrains_mono, FontWeight.Bold)
)

data class BrandExtras(
    val primary: Color = Color(0xFFA855F7),
    val accent: Color = Color(0xFF38BDF8),
    val coral: Color = Color(0xFFFF7E5F),
    val magenta: Color = Color(0xFFEC4899),
    val emerald: Color = Color(0xFF4ADE80),
    val amber: Color = Color(0xFFFBBF24),
    val danger: Color = Color(0xFFF87171),
    val sidebar: Color = Color(0xFF101522),
    val surfaceElevated: Color = Color(0xFF242E42),
    val muted: Color = Color(0xFF94A3B8)
)

val LocalBrandExtras = staticCompositionLocalOf { BrandExtras() }

fun parseHexColor(hex: String, fallback: Color): Color {
    return try {
        val clean = hex.trim().removePrefix("#")
        val value = when (clean.length) {
            6 -> 0xFF000000 or clean.toLong(16)
            8 -> clean.toLong(16)
            else -> return fallback
        }
        Color(value)
    } catch (_: Exception) {
        fallback
    }
}

val AppTypography = Typography(
    displaySmall = TextStyle(
        fontFamily = DisplayFontFamily,
        fontWeight = FontWeight.ExtraBold,
        fontSize = 30.sp,
        lineHeight = 36.sp,
        letterSpacing = (-0.5).sp
    ),
    headlineMedium = TextStyle(
        fontFamily = DisplayFontFamily,
        fontWeight = FontWeight.Bold,
        fontSize = 22.sp,
        lineHeight = 28.sp,
        letterSpacing = (-0.3).sp
    ),
    titleLarge = TextStyle(
        fontFamily = DisplayFontFamily,
        fontWeight = FontWeight.Bold,
        fontSize = 18.sp,
        lineHeight = 24.sp
    ),
    titleMedium = TextStyle(
        fontFamily = DisplayFontFamily,
        fontWeight = FontWeight.SemiBold,
        fontSize = 15.sp,
        lineHeight = 20.sp
    ),
    bodyLarge = TextStyle(
        fontFamily = BodyFontFamily,
        fontWeight = FontWeight.Normal,
        fontSize = 15.sp,
        lineHeight = 22.sp
    ),
    bodyMedium = TextStyle(
        fontFamily = BodyFontFamily,
        fontWeight = FontWeight.Normal,
        fontSize = 13.5.sp,
        lineHeight = 19.sp
    ),
    bodySmall = TextStyle(
        fontFamily = BodyFontFamily,
        fontWeight = FontWeight.Normal,
        fontSize = 12.sp,
        lineHeight = 16.sp
    ),
    labelLarge = TextStyle(
        fontFamily = BodyFontFamily,
        fontWeight = FontWeight.SemiBold,
        fontSize = 13.sp,
        lineHeight = 18.sp
    ),
    labelSmall = TextStyle(
        fontFamily = BodyFontFamily,
        fontWeight = FontWeight.Bold,
        fontSize = 11.sp,
        lineHeight = 14.sp,
        letterSpacing = 0.6.sp
    )
)

val AppShapes = Shapes(
    small = RoundedCornerShape(10.dp),
    medium = RoundedCornerShape(16.dp),
    large = RoundedCornerShape(22.dp)
)

@Composable
fun FreakinAdsTheme(
    brand: BrandConfig,
    content: @Composable () -> Unit
) {
    val primary = parseHexColor(brand.primaryColor, Color(0xFFA855F7))
    val accent = parseHexColor(brand.accentColor, Color(0xFF38BDF8))
    val bg = parseHexColor(brand.backgroundColor, Color(0xFF151B28))
    val surface = parseHexColor(brand.surfaceColor, Color(0xFF1D2536))
    val sidebar = parseHexColor(brand.sidebarBg, Color(0xFF101522))
    val text = parseHexColor(brand.textColor, Color(0xFFF8FAFC))
    val muted = parseHexColor(brand.mutedColor, Color(0xFF94A3B8))

    val colorScheme = darkColorScheme(
        primary = primary,
        onPrimary = Color.White,
        primaryContainer = primary.copy(alpha = 0.22f),
        onPrimaryContainer = text,
        secondary = accent,
        onSecondary = Color(0xFF09111E),
        secondaryContainer = accent.copy(alpha = 0.18f),
        onSecondaryContainer = text,
        tertiary = Color(0xFFFF7E5F),
        background = bg,
        onBackground = text,
        surface = surface,
        onSurface = text,
        surfaceVariant = Color(0xFF242E42),
        onSurfaceVariant = muted,
        outline = Color(0x3394A3B8),
        outlineVariant = Color(0x1E94A3B8),
        error = Color(0xFFF87171),
        onError = Color(0xFF1A0707)
    )

    val extras = BrandExtras(
        primary = primary,
        accent = accent,
        sidebar = sidebar,
        muted = muted
    )

    CompositionLocalProvider(LocalBrandExtras provides extras) {
        MaterialTheme(
            colorScheme = colorScheme,
            typography = AppTypography,
            shapes = AppShapes,
            content = content
        )
    }
}
