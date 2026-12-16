package com.example.ui.screens

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.DeleteOutline
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.GroupWork
import androidx.compose.material.icons.filled.Pause
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.data.model.Campaign
import com.example.data.model.TargetAudience
import com.example.ui.components.GlassCard
import com.example.ui.components.PlatformPill
import com.example.ui.components.StatusPill
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel

@Composable
fun CampaignsScreen(viewModel: MainViewModel) {
    val extras = LocalBrandExtras.current
    val campaigns by viewModel.filteredCampaigns.collectAsStateWithLifecycle()
    val locations by viewModel.locations.collectAsStateWithLifecycle()
    val selectedLocationId by viewModel.selectedLocationId.collectAsStateWithLifecycle()
    val selectedGroups by viewModel.selectedCampaignGroups.collectAsStateWithLifecycle()

    var search by remember { mutableStateOf("") }
    var platformFilter by remember { mutableStateOf("ALL") }
    var statusFilter by remember { mutableStateOf("ALL") }
    var editorTarget by remember { mutableStateOf<Campaign?>(null) }
    var showCreateDialog by remember { mutableStateOf(false) }

    val visible = remember(campaigns, search, platformFilter, statusFilter) {
        campaigns.filter { c ->
            val okSearch = search.isBlank() || c.name.contains(search, ignoreCase = true) ||
                c.objective.contains(search, ignoreCase = true)
            val okPlat = platformFilter == "ALL" || c.platform.equals(platformFilter, ignoreCase = true)
            val okStatus = statusFilter == "ALL" || c.status.equals(statusFilter, ignoreCase = true)
            okSearch && okPlat && okStatus
        }
    }

    Scaffold(
        containerColor = Color.Transparent,
        floatingActionButton = {
            FloatingActionButton(
                onClick = { showCreateDialog = true },
                containerColor = extras.primary,
                contentColor = Color.White,
                modifier = Modifier.testTag("create_campaign_button")
            ) {
                Icon(Icons.Default.Add, contentDescription = "Create Campaign")
            }
        }
    ) { innerPadding ->
        LazyColumn(
            modifier = Modifier.fillMaxSize().padding(innerPadding),
            contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 88.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            item {
                Column {
                    Text("Campaigns Manager", style = MaterialTheme.typography.headlineMedium)
                    Text("${visible.size} campaigns in active view", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                }
            }

            item {
                OutlinedTextField(
                    value = search,
                    onValueChange = { search = it },
                    leadingIcon = { Icon(Icons.Default.Search, contentDescription = null) },
                    placeholder = { Text("Search campaigns or objectives...") },
                    modifier = Modifier.fillMaxWidth().testTag("campaign_search_input"),
                    singleLine = true
                )
            }

            item {
                Row(
                    modifier = Modifier.horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    listOf("ALL", "ACTIVE", "PAUSED").forEach { st ->
                        FilterChip(selected = statusFilter == st, onClick = { statusFilter = st }, label = { Text(st) })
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

            items(visible, key = { it.id }) { campaign ->
                GlassCard {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                            PlatformPill(campaign.platform)
                            StatusPill(campaign.status)
                        }
                        Text(
                            "$${campaign.dailyBudget.toInt()}/day",
                            style = MaterialTheme.typography.labelLarge.copy(fontFamily = MonoFontFamily),
                            color = extras.accent
                        )
                    }

                    Spacer(Modifier.height(8.dp))
                    Text(campaign.name, style = MaterialTheme.typography.titleMedium)
                    Text(
                        "${campaign.objective} · ${campaign.locationName.ifBlank { campaign.adAccountName }}",
                        style = MaterialTheme.typography.bodySmall,
                        color = extras.muted
                    )
                    if (!campaign.headline.isNullOrBlank()) {
                        Spacer(Modifier.height(4.dp))
                        Text("Ad Headline: ${campaign.headline}", style = MaterialTheme.typography.bodySmall, color = extras.accent)
                    }

                    Spacer(Modifier.height(8.dp))
                    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                        Text("Spend $${campaign.spend.toInt()}", style = MaterialTheme.typography.bodySmall.copy(fontFamily = MonoFontFamily))
                        Text("${campaign.leads} leads", style = MaterialTheme.typography.bodySmall.copy(fontFamily = MonoFontFamily), color = extras.emerald)
                        Text("${"%.1f".format(campaign.roi)}x ROAS", style = MaterialTheme.typography.bodySmall.copy(fontFamily = MonoFontFamily), color = extras.primary)
                    }

                    Spacer(Modifier.height(8.dp))
                    HorizontalDivider()
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        IconButton(onClick = { viewModel.toggleCampaign(campaign) }) {
                            Icon(
                                if (campaign.status == "ACTIVE") Icons.Default.Pause else Icons.Default.PlayArrow,
                                contentDescription = if (campaign.status == "ACTIVE") "Pause Campaign" else "Activate Campaign",
                                tint = if (campaign.status == "ACTIVE") extras.amber else extras.emerald
                            )
                        }
                        IconButton(onClick = { viewModel.loadAdGroups(campaign) }) {
                            Icon(Icons.Default.GroupWork, contentDescription = "View Ad Groups", tint = extras.accent)
                        }
                        IconButton(onClick = { editorTarget = campaign }) {
                            Icon(Icons.Default.Edit, contentDescription = "Edit Campaign", tint = extras.primary)
                        }
                        IconButton(onClick = { viewModel.deleteCampaign(campaign.id) }) {
                            Icon(Icons.Default.DeleteOutline, contentDescription = "Delete Campaign", tint = extras.danger)
                        }
                    }
                }
            }
        }
    }

    // Create / Edit Dialog
    if (showCreateDialog || editorTarget != null) {
        val editing = editorTarget
        CampaignEditorDialog(
            initial = editing,
            defaultLocationId = selectedLocationId.ifBlank { locations.firstOrNull()?.id ?: "loc-demo-1" },
            onDismiss = {
                showCreateDialog = false
                editorTarget = null
            },
            onSave = { name, plat, obj, budget, headline, url, geoStr, interestsStr ->
                val aud = TargetAudience(
                    locations = geoStr.split(",").map { it.trim() }.filter { it.isNotEmpty() }.ifEmpty { listOf("United States") },
                    interests = interestsStr.split(",").map { it.trim() }.filter { it.isNotEmpty() }
                )
                if (editing == null) {
                    viewModel.createCampaign(
                        name = name,
                        platform = plat,
                        objective = obj,
                        dailyBudget = budget,
                        locationId = selectedLocationId.ifBlank { locations.firstOrNull()?.id ?: "loc-demo-1" },
                        headline = headline,
                        landingUrl = url,
                        audience = aud
                    )
                } else {
                    viewModel.updateCampaign(
                        editing.copy(
                            name = name,
                            platform = plat,
                            objective = obj,
                            dailyBudget = budget,
                            headline = headline.ifBlank { null },
                            landingUrl = url.ifBlank { null },
                            targetAudience = aud
                        )
                    )
                }
                showCreateDialog = false
                editorTarget = null
            }
        )
    }

    // Ad Groups Viewer Dialog
    val groupPair = selectedGroups
    if (groupPair != null) {
        Dialog(onDismissRequest = { viewModel.dismissAdGroups() }) {
            GlassCard(highlightBorder = true) {
                Text("Ad Groups: ${groupPair.first.name}", style = MaterialTheme.typography.titleMedium)
                Spacer(Modifier.height(10.dp))
                groupPair.second.forEach { g ->
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text(g.name, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                            Text("${g.targeting} · ${g.budgetShare}% budget", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                        }
                        Column(horizontalAlignment = Alignment.End) {
                            StatusPill(g.status)
                            Text("${g.results} results", style = MaterialTheme.typography.bodySmall, color = extras.emerald)
                        }
                    }
                    HorizontalDivider()
                }
                Spacer(Modifier.height(8.dp))
                OutlinedButton(onClick = { viewModel.dismissAdGroups() }, modifier = Modifier.fillMaxWidth()) {
                    Text("Close")
                }
            }
        }
    }
}

@Composable
private fun CampaignEditorDialog(
    initial: Campaign?,
    defaultLocationId: String,
    onDismiss: () -> Unit,
    onSave: (name: String, platform: String, objective: String, budget: Double, headline: String, landingUrl: String, geo: String, interests: String) -> Unit
) {
    val extras = LocalBrandExtras.current
    var name by remember { mutableStateOf(initial?.name ?: "") }
    var platform by remember { mutableStateOf(initial?.platform ?: "facebook") }
    var objective by remember { mutableStateOf(initial?.objective ?: "Leads & Appointments") }
    var budget by remember { mutableStateOf((initial?.dailyBudget ?: 75.0).toInt().toString()) }
    var headline by remember { mutableStateOf(initial?.headline ?: "") }
    var url by remember { mutableStateOf(initial?.landingUrl ?: "https://hoooplaaa.space/offer") }
    var geo by remember { mutableStateOf(initial?.targetAudience?.locations?.joinToString(", ") ?: "Dhaka, Austin TX") }
    var interests by remember { mutableStateOf(initial?.targetAudience?.interests?.joinToString(", ") ?: "High-Intent Buyers") }

    Dialog(onDismissRequest = onDismiss) {
        GlassCard(highlightBorder = true) {
            Column(
                modifier = Modifier.fillMaxWidth().verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Text(if (initial == null) "Launch New Campaign" else "Edit Campaign", style = MaterialTheme.typography.titleLarge)
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("Campaign Name *") },
                    modifier = Modifier.fillMaxWidth().testTag("campaign_name_input")
                )
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                    listOf("google", "facebook", "tiktok", "linkedin").forEach { pl ->
                        FilterChip(selected = platform == pl, onClick = { platform = pl }, label = { Text(pl.uppercase()) })
                    }
                }
                OutlinedTextField(value = objective, onValueChange = { objective = it }, label = { Text("Objective") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(value = budget, onValueChange = { budget = it }, label = { Text("Daily Budget ($ USD)") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(value = headline, onValueChange = { headline = it }, label = { Text("Primary Ad Headline") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(value = url, onValueChange = { url = it }, label = { Text("Landing Page URL") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(value = geo, onValueChange = { geo = it }, label = { Text("Target Geo Locations") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(value = interests, onValueChange = { interests = it }, label = { Text("Audience Interests") }, modifier = Modifier.fillMaxWidth())

                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                    TextButton(onClick = onDismiss, modifier = Modifier.weight(1f)) { Text("Cancel") }
                    Button(
                        onClick = {
                            onSave(name.trim(), platform, objective, budget.toDoubleOrNull() ?: 50.0, headline, url, geo, interests)
                        },
                        enabled = name.isNotBlank(),
                        colors = ButtonDefaults.buttonColors(containerColor = extras.primary),
                        modifier = Modifier.weight(1f).testTag("save_campaign_button")
                    ) {
                        Text(if (initial == null) "Launch" else "Save")
                    }
                }
            }
        }
    }
}
