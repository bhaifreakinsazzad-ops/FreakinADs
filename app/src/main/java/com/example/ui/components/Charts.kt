package com.example.ui.components

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.example.data.model.Campaign
import com.example.data.model.CampaignTimePoint
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import kotlin.math.cos
import kotlin.math.sin

@Composable
fun AttributionOrbitCard(
    activeCampaigns: Int,
    totalRoas: Double,
    modifier: Modifier = Modifier
) {
    val extras = LocalBrandExtras.current
    val infinite = rememberInfiniteTransition(label = "orbit")
    val angle by infinite.animateFloat(
        initialValue = 0f,
        targetValue = 360f,
        animationSpec = infiniteRepeatable(tween(14000, easing = LinearEasing), RepeatMode.Restart),
        label = "orbitAngle"
    )

    GlassCard(modifier = modifier, highlightBorder = true) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Box(
                modifier = Modifier.size(110.dp),
                contentAlignment = Alignment.Center
            ) {
                Canvas(modifier = Modifier.size(110.dp)) {
                    val cx = size.width / 2f
                    val cy = size.height / 2f
                    val r = size.minDimension * 0.36f
                    drawCircle(
                        brush = Brush.radialGradient(
                            colors = listOf(extras.primary.copy(alpha = 0.28f), Color.Transparent),
                            center = Offset(cx, cy),
                            radius = r * 1.4f
                        )
                    )
                    drawCircle(
                        color = extras.accent.copy(alpha = 0.3f),
                        radius = r,
                        style = Stroke(width = 2.dp.toPx())
                    )
                    drawCircle(
                        color = extras.primary.copy(alpha = 0.25f),
                        radius = r * 0.68f,
                        style = Stroke(width = 1.5.dp.toPx())
                    )
                    // Fibonacci particle dots
                    for (i in 0 until 18) {
                        val theta = Math.toRadians((i * 20.0 + angle * 0.5))
                        val rad = r * (0.45f + 0.5f * ((i % 3) / 2f))
                        val px = cx + (cos(theta) * rad).toFloat()
                        val py = cy + (sin(theta) * rad * 0.72).toFloat()
                        val dotColor = when (i % 4) {
                            0 -> extras.accent
                            1 -> extras.primary
                            2 -> extras.coral
                            else -> extras.emerald
                        }
                        drawCircle(color = dotColor, radius = 2.5.dp.toPx(), center = Offset(px, py))
                    }
                    // Orbiting channel nodes
                    val radAngle = Math.toRadians(angle.toDouble())
                    drawCircle(
                        color = extras.accent,
                        radius = 4.5.dp.toPx(),
                        center = Offset(cx + (cos(radAngle) * r).toFloat(), cy + (sin(radAngle) * r).toFloat())
                    )
                    drawCircle(
                        color = extras.coral,
                        radius = 4.dp.toPx(),
                        center = Offset(cx + (cos(radAngle + 2.1) * r * 0.68f).toFloat(), cy + (sin(radAngle + 2.1) * r * 0.68f).toFloat())
                    )
                }
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(
                        "${"%.1f".format(totalRoas)}x",
                        style = MaterialTheme.typography.titleLarge.copy(fontFamily = MonoFontFamily),
                        color = Color.White
                    )
                    Text("ROAS", style = MaterialTheme.typography.labelSmall, color = extras.accent)
                }
            }

            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text("Live Attribution Mesh", style = MaterialTheme.typography.titleMedium)
                Text(
                    "$activeCampaigns active campaigns syncing across Google, Meta, TikTok & LinkedIn with Bangla QR payment verification.",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted
                )
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    PlatformPill("google")
                    PlatformPill("facebook")
                    PlatformPill("tiktok")
                }
            }
        }
    }
}

@Composable
fun TimeSeriesCanvasChart(
    points: List<CampaignTimePoint>,
    modifier: Modifier = Modifier
) {
    val extras = LocalBrandExtras.current
    var showImpressions by remember { mutableStateOf(true) }
    var showClicks by remember { mutableStateOf(true) }
    var showConversions by remember { mutableStateOf(true) }

    Column(modifier = modifier.fillMaxWidth()) {
        Row(
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            modifier = Modifier.fillMaxWidth()
        ) {
            FilterChip(
                selected = showImpressions,
                onClick = { showImpressions = !showImpressions },
                label = { Text("Impressions", style = MaterialTheme.typography.bodySmall) }
            )
            FilterChip(
                selected = showClicks,
                onClick = { showClicks = !showClicks },
                label = { Text("Clicks", style = MaterialTheme.typography.bodySmall) }
            )
            FilterChip(
                selected = showConversions,
                onClick = { showConversions = !showConversions },
                label = { Text("Leads", style = MaterialTheme.typography.bodySmall) }
            )
        }
        Spacer(Modifier.height(8.dp))

        if (points.isEmpty() || points.all { it.impressions == 0L && it.clicks == 0L }) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(170.dp),
                contentAlignment = Alignment.Center
            ) {
                Text("No delivery time-series data yet", color = extras.muted, style = MaterialTheme.typography.bodySmall)
            }
            return
        }

        Canvas(
            modifier = Modifier
                .fillMaxWidth()
                .height(180.dp)
        ) {
            val w = size.width
            val h = size.height
            val padB = 18.dp.toPx()
            val chartH = h - padB
            val stepX = if (points.size > 1) w / (points.size - 1) else w

            // Subtle horizontal grid
            for (g in 0..3) {
                val y = chartH * (g / 3f)
                drawLine(
                    color = Color.White.copy(alpha = 0.08f),
                    start = Offset(0f, y),
                    end = Offset(w, y),
                    strokeWidth = 1.dp.toPx()
                )
            }

            fun drawSeries(values: List<Float>, color: Color, fillArea: Boolean) {
                val maxVal = (values.maxOrNull() ?: 1f).coerceAtLeast(1f)
                val linePath = Path()
                val fillPath = Path()
                values.forEachIndexed { idx, v ->
                    val x = idx * stepX
                    val y = chartH - (v / maxVal) * (chartH * 0.88f)
                    if (idx == 0) {
                        linePath.moveTo(x, y)
                        fillPath.moveTo(x, chartH)
                        fillPath.lineTo(x, y)
                    } else {
                        linePath.lineTo(x, y)
                        fillPath.lineTo(x, y)
                    }
                    if (idx == values.lastIndex) {
                        fillPath.lineTo(x, chartH)
                        fillPath.close()
                    }
                }
                if (fillArea) {
                    drawPath(
                        path = fillPath,
                        brush = Brush.verticalGradient(listOf(color.copy(alpha = 0.28f), Color.Transparent))
                    )
                }
                drawPath(
                    path = linePath,
                    color = color,
                    style = Stroke(width = 2.4.dp.toPx(), cap = StrokeCap.Round)
                )
            }

            if (showImpressions) {
                drawSeries(points.map { it.impressions.toFloat() }, extras.accent, true)
            }
            if (showClicks) {
                drawSeries(points.map { it.clicks.toFloat() }, extras.primary, true)
            }
            if (showConversions) {
                drawSeries(points.map { it.conversions.toFloat() }, extras.emerald, false)
            }
        }

        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(points.first().label, style = MaterialTheme.typography.bodySmall, color = extras.muted)
            Text(points[points.size / 2].label, style = MaterialTheme.typography.bodySmall, color = extras.muted)
            Text(points.last().label, style = MaterialTheme.typography.bodySmall, color = extras.muted)
        }
    }
}

@Composable
fun SpendPipelineBarChart(
    campaigns: List<Campaign>,
    modifier: Modifier = Modifier
) {
    val extras = LocalBrandExtras.current
    val items = campaigns.filter { it.spend > 0 || it.pipelineValue > 0 }.take(5)
    if (items.isEmpty()) {
        Box(modifier = modifier.fillMaxWidth().height(150.dp), contentAlignment = Alignment.Center) {
            Text("No spend or pipeline data in filter", color = extras.muted, style = MaterialTheme.typography.bodySmall)
        }
        return
    }
    val maxVal = items.maxOf { maxOf(it.spend, it.pipelineValue) }.coerceAtLeast(1.0)

    Column(modifier = modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Box(Modifier.size(10.dp).background(extras.primary, RoundedCornerShape(3.dp)))
                Text("Ad Spend", style = MaterialTheme.typography.bodySmall, color = extras.muted)
            }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Box(Modifier.size(10.dp).background(extras.accent, RoundedCornerShape(3.dp)))
                Text("Attributed Pipeline", style = MaterialTheme.typography.bodySmall, color = extras.muted)
            }
        }

        items.forEach { c ->
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                    Text(c.name, style = MaterialTheme.typography.bodySmall, fontWeight = FontWeight.SemiBold, maxLines = 1)
                    Text(
                        "$${c.spend.toInt()} -> $${c.pipelineValue.toInt()}",
                        style = MaterialTheme.typography.bodySmall.copy(fontFamily = MonoFontFamily),
                        color = extras.muted
                    )
                }
                Canvas(modifier = Modifier.fillMaxWidth().height(16.dp)) {
                    val spendW = ((c.spend / maxVal) * size.width).toFloat().coerceAtLeast(4f)
                    val pipeW = ((c.pipelineValue / maxVal) * size.width).toFloat().coerceAtLeast(4f)
                    drawRoundRect(
                        color = extras.primary,
                        topLeft = Offset.Zero,
                        size = Size(spendW, 6.dp.toPx()),
                        cornerRadius = androidx.compose.ui.geometry.CornerRadius(4f, 4f)
                    )
                    drawRoundRect(
                        color = extras.accent,
                        topLeft = Offset(0f, 8.dp.toPx()),
                        size = Size(pipeW, 6.dp.toPx()),
                        cornerRadius = androidx.compose.ui.geometry.CornerRadius(4f, 4f)
                    )
                }
            }
        }
    }
}
