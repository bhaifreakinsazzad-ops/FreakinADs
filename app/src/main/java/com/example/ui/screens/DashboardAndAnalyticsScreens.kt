package com.example.ui.screens

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.TrendingUp
import androidx.compose.material.icons.filled.AccountTree
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.ExpandMore
import androidx.compose.material.icons.filled.Insights
import androidx.compose.material.icons.filled.Psychology
import androidx.compose.material.icons.filled.ReceiptLong
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.data.model.AiUiState
import com.example.data.model.DashboardAuditResult
import com.example.ui.components.AiErrorBanner
import com.example.ui.components.AttributionOrbitCard
import com.example.ui.components.GlassCard
import com.example.ui.components.GradientActionButton
import com.example.ui.components.KpiTile
import com.example.ui.components.PlatformPill
import com.example.ui.components.SpendPipelineBarChart
import com.example.ui.components.StatusPill
import com.example.ui.components.TimeSeriesCanvasChart
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel
import java.text.NumberFormat
import java.util.Locale

@Composable
fun DashboardScreen(
    viewModel: MainViewModel,
    onOpenAnalytics: () -> Unit,
    onOpenIntelHub: () -> Unit,
    onOpenAiStudio: () -> Unit,
    onOpenOrderDesk: () -> Unit
) {
    val extras = LocalBrandExtras.current
    val brand by viewModel.brand.collectAsStateWithLifecycle()
    val locations by viewModel.locations.collectAsStateWithLifecycle()
    val selectedLocationId by viewModel.selectedLocationId.collectAsStateWithLifecycle()
    val summary by viewModel.summary.collectAsStateWithLifecycle()
    val campaigns by viewModel.filteredCampaigns.collectAsStateWithLifecycle()
    val platforms by viewModel.platforms.collectAsStateWithLifecycle()
    val orderStats by viewModel.orderStats.collectAsStateWithLifecycle()
    val auditState by viewModel.auditState.collectAsStateWithLifecycle()
    val settings by viewModel.connectionSettings.collectAsStateWithLifecycle()

    var locationMenuOpen by remember { mutableStateOf(false) }
    val selectedLocationName = locations.firstOrNull { it.id == selectedLocationId }?.name ?: "All Sub-Accounts"
    val isLive = settings.ghlToken.isNotBlank() && settings.ghlLocationId.isNotBlank()

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        item {
            GlassCard {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(
                            text = "${brand.name} · ${brand.owner}",
                            style = MaterialTheme.typography.labelSmall,
                            color = extras.accent
                        )
                        Spacer(Modifier.height(4.dp))
                        Text(
                            text = "Agency Command Overview",
                            style = MaterialTheme.typography.headlineMedium
                        )
                    }
                    StatusPill(status = if (isLive) "CONNECTED" else "DEMO")
                }

                Spacer(Modifier.height(12.dp))
                Box {
                    OutlinedButton(
                        onClick = { locationMenuOpen = true },
                        modifier = Modifier
                            .fillMaxWidth()
                            .testTag("subaccount_selector_button")
                    ) {
                        Text(
                            text = "Sub-Account: $selectedLocationName",
                            modifier = Modifier.weight(1f),
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis
                        )
                        Icon(Icons.Default.ExpandMore, contentDescription = "Select Sub-Account")
                    }
                    DropdownMenu(
                        expanded = locationMenuOpen,
                        onDismissRequest = { locationMenuOpen = false }
                    ) {
                        DropdownMenuItem(
                            text = { Text("All Sub-Accounts") },
                            onClick = {
                                viewModel.selectLocation("")
                                locationMenuOpen = false
                            }
                        )
                        locations.forEach { loc ->
                            DropdownMenuItem(
                                text = { Text(loc.name) },
                                onClick = {
                                    viewModel.selectLocation(loc.id)
                                    locationMenuOpen = false
                                }
                            )
                        }
                    }
                }
            }
        }

        item {
            AttributionOrbitCard(
                activeCampaigns = summary.activeCampaigns,
                totalRoas = summary.roi
            )
        }

        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                KpiTile(
                    label = "Total Spend",
                    value = "$${formatCompactNumber(summary.spend)}",
                    sub = "${summary.activeCampaigns}/${summary.totalCampaigns} active",
                    modifier = Modifier.weight(1f),
                    valueColor = extras.primary
                )
                KpiTile(
                    label = "Leads & Calls",
                    value = "${summary.leads}",
                    sub = "CPL $${"%.2f".format(summary.cpl)}",
                    modifier = Modifier.weight(1f),
                    valueColor = extras.emerald
                )
            }
        }

        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                KpiTile(
                    label = "Pipeline Value",
                    value = "$${formatCompactNumber(summary.pipelineValue)}",
                    sub = "Won $${formatCompactNumber(summary.pipelineWon)}",
                    modifier = Modifier.weight(1f),
                    valueColor = extras.accent
                )
                KpiTile(
                    label = "Agency Orders",
                    value = "${orderStats.open} Open",
                    sub = "$${formatCompactNumber(orderStats.revenue)} billed",
                    modifier = Modifier.weight(1f),
                    valueColor = extras.amber
                )
            }
        }

        // 4-Stage Value Flow
        item {
            GlassCard {
                Text("4-Stage Attribution Value Flow", style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(10.dp))
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    ValueFlowChip("1. Impressions", formatCompactCount(summary.impressions), extras.muted)
                    ValueFlowChip("2. Clicks", "${formatCompactCount(summary.clicks)} (${"%.2f".format(summary.ctr)}%)", extras.accent)
                    ValueFlowChip("3. Leads", "${summary.leads} ($${"%.1f".format(summary.cpl)} CPL)", extras.primary)
                    ValueFlowChip("4. Pipeline", "$${formatCompactNumber(summary.pipelineValue)} (${"%.1f".format(summary.roi)}x)", extras.emerald)
                }
            }
        }

        // Quick Navigation Jump Row
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                QuickJumpCard(
                    title = "Client Analytics",
                    subtitle = "Time-series & funnel",
                    icon = Icons.Default.Insights,
                    tint = extras.accent,
                    modifier = Modifier.weight(1f).testTag("open_analytics_button"),
                    onClick = onOpenAnalytics
                )
                QuickJumpCard(
                    title = "AI Intel Hub",
                    subtitle = "Scorer, Chat, Docs, Voice",
                    icon = Icons.Default.Psychology,
                    tint = extras.primary,
                    modifier = Modifier.weight(1f).testTag("open_intel_hub_button"),
                    onClick = onOpenIntelHub
                )
            }
        }

        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                QuickJumpCard(
                    title = "Zero-Login Studio",
                    subtitle = "Copy, ROAS & Landing",
                    icon = Icons.Default.AutoAwesome,
                    tint = extras.coral,
                    modifier = Modifier.weight(1f),
                    onClick = onOpenAiStudio
                )
                QuickJumpCard(
                    title = "Order Desk",
                    subtitle = "Bangla QR + 6-Stage",
                    icon = Icons.Default.ReceiptLong,
                    tint = extras.emerald,
                    modifier = Modifier.weight(1f),
                    onClick = onOpenOrderDesk
                )
            }
        }

        // AI Portfolio Audit Card
        item {
            GlassCard(highlightBorder = true) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text("AI Portfolio Audit", style = MaterialTheme.typography.titleMedium)
                        Text(
                            "Powered by ${brand.aiProvider}",
                            style = MaterialTheme.typography.bodySmall,
                            color = extras.muted
                        )
                    }
                    GradientActionButton(
                        text = if (auditState is AiUiState.Loading) "Auditing..." else "Run AI ROAS Audit",
                        enabled = auditState !is AiUiState.Loading,
                        onClick = { viewModel.runDashboardAudit() },
                        testTag = "run_ai_audit_button"
                    )
                }

                when (val s = auditState) {
                    is AiUiState.Loading -> {
                        Spacer(Modifier.height(12.dp))
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                            Text("Analyzing campaign ROAS, CPA & channel mix...", style = MaterialTheme.typography.bodySmall)
                        }
                    }
                    is AiUiState.Error -> {
                        Spacer(Modifier.height(12.dp))
                        AiErrorBanner(s.message)
                    }
                    is AiUiState.Success<DashboardAuditResult> -> {
                        Spacer(Modifier.height(12.dp))
                        HorizontalDivider()
                        Spacer(Modifier.height(10.dp))
                        Text(s.data.headline, style = MaterialTheme.typography.titleMedium, color = extras.accent)
                        Spacer(Modifier.height(8.dp))
                        s.data.recommendations.forEachIndexed { idx, rec ->
                            Text(
                                text = "${idx + 1}. $rec",
                                style = MaterialTheme.typography.bodySmall,
                                modifier = Modifier.padding(vertical = 3.dp)
                            )
                        }
                    }
                    else -> {}
                }
            }
        }

        // Connected Platform Summary
        item {
            GlassCard {
                Text("Channel Mesh Health", style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(10.dp))
                platforms.forEach { p ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text(p.label, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                            Text(p.blurb, style = MaterialTheme.typography.bodySmall, color = extras.muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        StatusPill(p.status)
                    }
                }
            }
        }

        // Top Campaigns Snapshot
        item {
            Text("Top Performing Campaigns", style = MaterialTheme.typography.titleMedium)
        }
        items(campaigns.take(4), key = { it.id }) { c ->
            GlassCard {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        PlatformPill(c.platform)
                        StatusPill(c.status)
                    }
                    Text(
                        "${"%.1f".format(c.roi)}x ROAS",
                        style = MaterialTheme.typography.labelLarge.copy(fontFamily = MonoFontFamily),
                        color = extras.emerald
                    )
                }
                Spacer(Modifier.height(8.dp))
                Text(c.name, style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(4.dp))
                Text(
                    "Spend $${c.spend.toInt()} · ${c.leads} leads · $${c.pipelineValue.toInt()} pipeline",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted
                )
            }
        }
    }
}

@Composable
fun ClientAnalyticsScreen(
    viewModel: MainViewModel,
    onBack: () -> Unit
) {
    BackHandler(onBack = onBack)
    val extras = LocalBrandExtras.current
    val allCampaigns by viewModel.filteredCampaigns.collectAsStateWithLifecycle()
    val adAccounts by viewModel.adAccounts.collectAsStateWithLifecycle()

    var dayRange by remember { mutableIntStateOf(14) }
    var statusFilter by remember { mutableStateOf("ALL") }
    var platformFilter by remember { mutableStateOf("ALL") }
    var query by remember { mutableStateOf("") }

    val filtered = remember(allCampaigns, statusFilter, platformFilter, query) {
        allCampaigns.filter { c ->
            val okStatus = statusFilter == "ALL" || c.status.equals(statusFilter, ignoreCase = true)
            val okPlat = platformFilter == "ALL" || c.platform.equals(platformFilter, ignoreCase = true)
            val okQuery = query.isBlank() || c.name.contains(query, ignoreCase = true)
            okStatus && okPlat && okQuery
        }
    }
    val series = remember(filtered, dayRange) { viewModel.buildTimeSeries(filtered, dayRange) }
    val totalSpend = filtered.sumOf { it.spend }
    val totalLeads = filtered.sumOf { it.leads }
    val totalPipeline = filtered.sumOf { it.pipelineValue }

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                IconButton(onClick = onBack, modifier = Modifier.testTag("analytics_back_button")) {
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back to Dashboard")
                }
                Column {
                    Text("Client Analytics", style = MaterialTheme.typography.headlineMedium)
                    Text("Delivery curves, pipeline funnel & ad accounts", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                }
            }
        }

        item {
            OutlinedTextField(
                value = query,
                onValueChange = { query = it },
                leadingIcon = { Icon(Icons.Default.Search, contentDescription = null) },
                placeholder = { Text("Search campaigns in analytics...") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
        }

        item {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SingleChoiceSegmentedButtonRow(modifier = Modifier.fillMaxWidth()) {
                    listOf(7, 14, 30).forEachIndexed { idx, d ->
                        SegmentedButton(
                            selected = dayRange == d,
                            onClick = { dayRange = d },
                            shape = SegmentedButtonDefaults.itemShape(index = idx, count = 3)
                        ) {
                            Text("${d}D")
                        }
                    }
                }
                Row(
                    modifier = Modifier.horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    listOf("ALL", "ACTIVE", "PAUSED").forEach { st ->
                        FilterChip(
                            selected = statusFilter == st,
                            onClick = { statusFilter = st },
                            label = { Text(st) }
                        )
                    }
                    listOf("ALL", "google", "facebook", "tiktok", "linkedin").forEach { pl ->
                        FilterChip(
                            selected = platformFilter == pl,
                            onClick = { platformFilter = pl },
                            label = { Text(if (pl == "ALL") "All Channels" else pl.uppercase()) }
                        )
                    }
                }
            }
        }

        item {
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                KpiTile("Filtered Spend", "$${formatCompactNumber(totalSpend)}", "${filtered.size} campaigns", Modifier.weight(1f), extras.primary)
                KpiTile("Filtered Leads", "$totalLeads", "Pipeline $${formatCompactNumber(totalPipeline)}", Modifier.weight(1f), extras.emerald)
            }
        }

        item {
            GlassCard {
                Text("Performance Over Time (${dayRange}D)", style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(8.dp))
                TimeSeriesCanvasChart(points = series)
            }
        }

        item {
            GlassCard {
                Text("Spend vs Attributed Pipeline", style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(10.dp))
                SpendPipelineBarChart(campaigns = filtered)
            }
        }

        item {
            Text("Connected Ad Accounts (${adAccounts.size})", style = MaterialTheme.typography.titleMedium)
        }
        items(adAccounts, key = { it.id }) { acc ->
            GlassCard {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(acc.name, style = MaterialTheme.typography.titleMedium)
                        Text(
                            "${acc.type.uppercase()} · Daily cap $${acc.dailyBudget.toInt()} · Lifetime $${acc.lifetimeSpend.toInt()}",
                            style = MaterialTheme.typography.bodySmall,
                            color = extras.muted
                        )
                    }
                    StatusPill(acc.status)
                }
            }
        }
    }
}

@Composable
private fun ValueFlowChip(title: String, metric: String, color: Color) {
    Surface(
        shape = RoundedCornerShape(12.dp),
        color = color.copy(alpha = 0.12f)
    ) {
        Column(modifier = Modifier.padding(horizontal = 12.dp, vertical = 10.dp)) {
            Text(title, style = MaterialTheme.typography.labelSmall, color = color)
            Spacer(Modifier.height(3.dp))
            Text(metric, style = MaterialTheme.typography.bodyMedium.copy(fontFamily = MonoFontFamily), fontWeight = FontWeight.Bold)
        }
    }
}

@Composable
private fun QuickJumpCard(
    title: String,
    subtitle: String,
    icon: androidx.compose.ui.graphics.vector.ImageVector,
    tint: Color,
    modifier: Modifier = Modifier,
    onClick: () -> Unit
) {
    Surface(
        onClick = onClick,
        modifier = modifier,
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.surface,
        border = androidx.compose.foundation.BorderStroke(1.dp, tint.copy(alpha = 0.35f))
    ) {
        Row(
            modifier = Modifier.padding(14.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Box(
                modifier = Modifier
                    .size(38.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(tint.copy(alpha = 0.16f)),
                contentAlignment = Alignment.Center
            ) {
                Icon(icon, contentDescription = title, tint = tint)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text(title, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = LocalBrandExtras.current.muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}

fun formatCompactNumber(value: Double): String {
    val nf = NumberFormat.getNumberInstance(Locale.US)
    nf.maximumFractionDigits = 0
    return nf.format(value)
}

fun formatCompactCount(value: Long): String {
    return when {
        value >= 1_000_000 -> "${"%.1f".format(value / 1_000_000.0)}M"
        value >= 1_000 -> "${"%.1f".format(value / 1_000.0)}K"
        else -> value.toString()
    }
}
