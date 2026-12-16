package com.example.ui.screens

import android.speech.tts.TextToSpeech
import android.webkit.WebView
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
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
import androidx.compose.material.icons.filled.BookmarkAdd
import androidx.compose.material.icons.filled.DeleteOutline
import androidx.compose.material.icons.filled.OpenInBrowser
import androidx.compose.material.icons.filled.RecordVoiceOver
import androidx.compose.material.icons.filled.Stop
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Tab
import androidx.compose.material3.ScrollableTabRow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.material3.TextButton
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.data.model.AdCopyPack
import com.example.data.model.AiUiState
import com.example.data.model.LandingPageDoc
import com.example.ui.components.AiErrorBanner
import com.example.ui.components.GlassCard
import com.example.ui.components.GradientActionButton
import com.example.ui.components.KpiTile
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel
import java.util.Locale

@Composable
fun AiStudioScreen(
    viewModel: MainViewModel,
    onJumpToOrderDesk: () -> Unit
) {
    val extras = LocalBrandExtras.current
    val context = LocalContext.current
    val brand by viewModel.brand.collectAsStateWithLifecycle()
    val adCopyState by viewModel.adCopyState.collectAsStateWithLifecycle()
    val vaultEntries by viewModel.vaultEntries.collectAsStateWithLifecycle()
    val landingPages by viewModel.landingPages.collectAsStateWithLifecycle()

    var selectedTab by remember { mutableIntStateOf(0) }
    val tabs = listOf("Ad Copy & Hooks", "Banner & Voice", "ROAS Planner", "Landing Builder", "Client Vault")

    // TextToSpeech instance properly released on dispose
    var ttsReady by remember { mutableStateOf(false) }
    var isSpeaking by remember { mutableStateOf(false) }
    val tts = remember {
        var instance: TextToSpeech? = null
        instance = TextToSpeech(context) { status ->
            if (status == TextToSpeech.SUCCESS) {
                instance?.language = Locale.US
                ttsReady = true
            }
        }
        instance
    }
    DisposableEffect(Unit) {
        onDispose {
            tts.stop()
            tts.shutdown()
        }
    }

    fun speakScript(text: String) {
        if (ttsReady && text.isNotBlank()) {
            tts.speak(text, TextToSpeech.QUEUE_FLUSH, null, "ad_studio_vo")
            isSpeaking = true
        } else {
            viewModel.showToast("Voice engine initializing...")
        }
    }

    // Shared Studio inputs
    var offer by remember { mutableStateOf("Free Smile Audit + $500 Off Invisalign") }
    var niche by remember { mutableStateOf("Dental / Healthcare") }
    var geo by remember { mutableStateOf("Dhaka & Austin Metro") }
    var tone by remember { mutableStateOf("Direct-Response") }
    var platform by remember { mutableStateOf("All Channels") }

    // Banner state
    var bannerHeadline by remember { mutableStateOf("Book Your Free Smile Audit Today") }
    var bannerCta by remember { mutableStateOf("Claim $500 Credit") }
    var voScript by remember { mutableStateOf("Stop scrolling! Book your complimentary 3D smile scan in 60 seconds and save $500 before Friday.") }

    // ROAS Planner state
    var budgetFloat by remember { mutableFloatStateOf(2500f) }
    var plannerIndustry by remember { mutableStateOf("Dental / MedSpa") }
    var plannerObjective by remember { mutableStateOf("Book Appointments") }
    val mediaPlan = remember(budgetFloat, plannerIndustry, plannerObjective) {
        viewModel.buildMediaPlan(budgetFloat.toDouble(), plannerIndustry, plannerObjective)
    }

    // Landing builder preview
    var previewDoc by remember { mutableStateOf<LandingPageDoc?>(null) }

    Column(modifier = Modifier.fillMaxSize()) {
        Surface(color = extras.sidebar) {
            Column(modifier = Modifier.padding(top = 12.dp)) {
                Text(
                    "Zero-Login AI Ad Studio",
                    style = MaterialTheme.typography.headlineMedium,
                    modifier = Modifier.padding(horizontal = 16.dp)
                )
                Text(
                    "Multi-channel ad copy, voiceover audition, ROAS planner & landing pages",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 2.dp)
                )
                ScrollableTabRow(
                    selectedTabIndex = selectedTab,
                    containerColor = extras.sidebar,
                    edgePadding = 12.dp
                ) {
                    tabs.forEachIndexed { idx, title ->
                        Tab(
                            selected = selectedTab == idx,
                            onClick = { selectedTab = idx },
                            text = { Text(title, maxLines = 1) }
                        )
                    }
                }
            }
        }

        when (selectedTab) {
            // 1. Ad Copy & Hooks
            0 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard {
                        Text("Campaign Offer Inputs", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(10.dp))
                        OutlinedTextField(
                            value = offer,
                            onValueChange = { offer = it },
                            label = { Text("Core Offer / Lead Magnet") },
                            modifier = Modifier.fillMaxWidth().testTag("studio_offer_input")
                        )
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                            OutlinedTextField(
                                value = niche,
                                onValueChange = { niche = it },
                                label = { Text("Niche") },
                                modifier = Modifier.weight(1f),
                                singleLine = true
                            )
                            OutlinedTextField(
                                value = geo,
                                onValueChange = { geo = it },
                                label = { Text("Target Geo") },
                                modifier = Modifier.weight(1f),
                                singleLine = true
                            )
                        }
                        Spacer(Modifier.height(8.dp))
                        Row(
                            modifier = Modifier.horizontalScroll(rememberScrollState()),
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            listOf("Direct-Response", "Luxury Editorial", "Urgent Offer", "B2B Executive").forEach { t ->
                                FilterChip(selected = tone == t, onClick = { tone = t }, label = { Text(t) })
                            }
                        }
                        Spacer(Modifier.height(10.dp))
                        GradientActionButton(
                            text = if (adCopyState is AiUiState.Loading) "Synthesizing Pack..." else "Generate Full Multi-Channel Ad Pack",
                            enabled = adCopyState !is AiUiState.Loading && offer.isNotBlank(),
                            onClick = { viewModel.generateAdCopy(offer, niche, geo, tone, platform) },
                            modifier = Modifier.fillMaxWidth(),
                            testTag = "generate_ad_copy_button"
                        )
                    }
                }

                when (val s = adCopyState) {
                    is AiUiState.Loading -> item {
                        GlassCard {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                CircularProgressIndicator(modifier = Modifier.size(20.dp), strokeWidth = 2.dp)
                                Text("Generating Google RSA, Meta, TikTok 15s UGC & LinkedIn B2B copy...")
                            }
                        }
                    }
                    is AiUiState.Error -> item { AiErrorBanner(s.message) }
                    is AiUiState.Success<AdCopyPack> -> {
                        val pack = s.data
                        item {
                            GlassCard(highlightBorder = true) {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.SpaceBetween,
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text("Predicted CTR: ${pack.predictedCtr} · ROAS ${pack.estimatedRoas}", style = MaterialTheme.typography.titleMedium, color = extras.emerald)
                                        Text("Model: ${pack.modelUsed}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                                    }
                                    IconButton(
                                        onClick = {
                                            viewModel.saveToVault(
                                                "ad_copy",
                                                pack.offerSummary.take(48),
                                                "Meta: ${pack.metaAd.headline}\n${pack.metaAd.primaryText}\nTikTok: ${pack.tiktokUgc.script15s}"
                                            )
                                        }
                                    ) {
                                        Icon(Icons.Default.BookmarkAdd, contentDescription = "Save to Client Vault", tint = extras.accent)
                                    }
                                }
                            }
                        }
                        item {
                            GlassCard {
                                Text("Google Responsive Search Ad", style = MaterialTheme.typography.titleMedium, color = extras.accent)
                                Spacer(Modifier.height(6.dp))
                                Text("Headlines: ${pack.googleRsa.headlines.joinToString(" | ")}", style = MaterialTheme.typography.bodySmall)
                                Spacer(Modifier.height(6.dp))
                                pack.googleRsa.descriptions.forEach { d ->
                                    Text("• $d", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                                }
                                Spacer(Modifier.height(6.dp))
                                Text("Keywords: ${pack.googleRsa.keywords.joinToString(", ")}", style = MaterialTheme.typography.bodySmall)
                            }
                        }
                        item {
                            GlassCard {
                                Text("Meta / Instagram Feed & Stories", style = MaterialTheme.typography.titleMedium, color = extras.primary)
                                Spacer(Modifier.height(6.dp))
                                Text("Hook: ${pack.metaAd.hook}", style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                                Spacer(Modifier.height(4.dp))
                                Text(pack.metaAd.primaryText, style = MaterialTheme.typography.bodySmall)
                                Spacer(Modifier.height(6.dp))
                                Text("Headline: ${pack.metaAd.headline} · CTA: ${pack.metaAd.cta}", style = MaterialTheme.typography.bodySmall, color = extras.accent)
                            }
                        }
                        item {
                            GlassCard {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.SpaceBetween,
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Text("TikTok 15s UGC Script", style = MaterialTheme.typography.titleMedium, color = extras.coral)
                                    OutlinedButton(onClick = { speakScript(pack.tiktokUgc.voiceoverTxt.ifBlank { pack.tiktokUgc.script15s }) }) {
                                        Icon(Icons.Default.RecordVoiceOver, contentDescription = null, modifier = Modifier.size(16.dp))
                                        Spacer(Modifier.width(6.dp))
                                        Text("Audition VO")
                                    }
                                }
                                Spacer(Modifier.height(6.dp))
                                Text("Visual Hook: ${pack.tiktokUgc.visualHook}", style = MaterialTheme.typography.bodySmall, color = extras.accent)
                                Spacer(Modifier.height(4.dp))
                                Text(pack.tiktokUgc.script15s, style = MaterialTheme.typography.bodySmall)
                            }
                        }
                        item {
                            GlassCard {
                                Text("LinkedIn B2B Sponsored Post", style = MaterialTheme.typography.titleMedium, color = extras.emerald)
                                Spacer(Modifier.height(6.dp))
                                Text(pack.linkedinB2b.headline, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                                Spacer(Modifier.height(4.dp))
                                Text(pack.linkedinB2b.intro, style = MaterialTheme.typography.bodySmall)
                                Spacer(Modifier.height(4.dp))
                                Text("Lead Magnet: ${pack.linkedinB2b.leadMagnet}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                            }
                        }
                    }
                    else -> {}
                }
            }

            // 2. Banner & Voice
            1 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("Live Creative Banner Preview", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(10.dp))
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(16.dp))
                                .background(
                                    Brush.linearGradient(
                                        listOf(extras.sidebar, extras.primary.copy(alpha = 0.72f), extras.accent.copy(alpha = 0.65f))
                                    )
                                )
                                .padding(20.dp)
                        ) {
                            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                                Text("${brand.logoText} ${brand.name.uppercase()}", style = MaterialTheme.typography.labelSmall, color = Color.White.copy(alpha = 0.85f))
                                Text(bannerHeadline, style = MaterialTheme.typography.headlineMedium, color = Color.White)
                                Text("$niche · $geo", style = MaterialTheme.typography.bodySmall, color = Color.White.copy(alpha = 0.85f))
                                Surface(shape = RoundedCornerShape(999.dp), color = Color.White) {
                                    Text(
                                        bannerCta,
                                        style = MaterialTheme.typography.labelLarge,
                                        color = extras.sidebar,
                                        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
                                    )
                                }
                            }
                        }
                        Spacer(Modifier.height(12.dp))
                        OutlinedTextField(
                            value = bannerHeadline,
                            onValueChange = { bannerHeadline = it },
                            label = { Text("Banner Headline") },
                            modifier = Modifier.fillMaxWidth()
                        )
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(
                            value = bannerCta,
                            onValueChange = { bannerCta = it },
                            label = { Text("CTA Badge Text") },
                            modifier = Modifier.fillMaxWidth()
                        )
                    }
                }

                item {
                    GlassCard {
                        Text("Voiceover Script Audition (Android TTS)", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(
                            value = voScript,
                            onValueChange = { voScript = it },
                            label = { Text("15s Voiceover Script") },
                            modifier = Modifier.fillMaxWidth(),
                            minLines = 3
                        )
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                            Button(
                                onClick = { speakScript(voScript) },
                                colors = ButtonDefaults.buttonColors(containerColor = extras.primary),
                                modifier = Modifier.weight(1f).testTag("tts_play_button")
                            ) {
                                Icon(Icons.Default.RecordVoiceOver, contentDescription = null)
                                Spacer(Modifier.width(6.dp))
                                Text("Audition Voice")
                            }
                            OutlinedButton(
                                onClick = {
                                    tts.stop()
                                    isSpeaking = false
                                },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.Stop, contentDescription = null)
                                Spacer(Modifier.width(6.dp))
                                Text("Stop")
                            }
                        }
                    }
                }
            }

            // 3. ROAS & Media Planner
            2 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("Monthly Ad Budget: $${budgetFloat.toInt()} USD (৳${formatCompactCount(mediaPlan.budgetBdt)} BDT)", style = MaterialTheme.typography.titleMedium)
                        Slider(
                            value = budgetFloat,
                            onValueChange = { budgetFloat = it },
                            valueRange = 300f..25000f,
                            modifier = Modifier.testTag("roas_budget_slider")
                        )
                        Row(
                            modifier = Modifier.horizontalScroll(rememberScrollState()),
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            listOf("Dental / MedSpa", "Real Estate", "E-Commerce", "SaaS / B2B").forEach { ind ->
                                FilterChip(selected = plannerIndustry == ind, onClick = { plannerIndustry = ind }, label = { Text(ind) })
                            }
                        }
                        Spacer(Modifier.height(6.dp))
                        Row(
                            modifier = Modifier.horizontalScroll(rememberScrollState()),
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            listOf("Book Appointments", "Direct E-Commerce Sales", "B2B Pipeline").forEach { obj ->
                                FilterChip(selected = plannerObjective == obj, onClick = { plannerObjective = obj }, label = { Text(obj) })
                            }
                        }
                    }
                }

                item {
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                        KpiTile("Est. Leads", "${mediaPlan.projectedLeads}", "CPL $${"%.2f".format(mediaPlan.projectedCpl)}", Modifier.weight(1f), extras.emerald)
                        KpiTile("Est. Pipeline", "$${formatCompactNumber(mediaPlan.projectedPipeline)}", "${mediaPlan.projectedRoas}x ROAS", Modifier.weight(1f), extras.accent)
                    }
                }

                item {
                    GlassCard {
                        Text("Channel Budget Split", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(10.dp))
                        mediaPlan.channelSplit.forEach { alloc ->
                            Column(modifier = Modifier.padding(vertical = 6.dp)) {
                                Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                                    Text("${alloc.label} (${alloc.sharePct}%)", style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                                    Text(
                                        "$${alloc.monthlyUsd.toInt()}/mo · $${"%.1f".format(alloc.dailyUsd)}/day",
                                        style = MaterialTheme.typography.bodySmall.copy(fontFamily = MonoFontFamily),
                                        color = extras.accent
                                    )
                                }
                                Spacer(Modifier.height(4.dp))
                                LinearProgressIndicator(
                                    progress = { alloc.sharePct / 100f },
                                    modifier = Modifier.fillMaxWidth().height(7.dp).clip(RoundedCornerShape(4.dp)),
                                    color = extras.primary
                                )
                                Text(alloc.role, style = MaterialTheme.typography.bodySmall, color = extras.muted)
                            }
                        }
                        Spacer(Modifier.height(10.dp))
                        GradientActionButton(
                            text = "Use Plan in Order Desk (${mediaPlan.recommendedService})",
                            onClick = {
                                viewModel.prefillOrderDesk(mediaPlan.recommendedKey, mediaPlan.draftBrief, mediaPlan.budgetUsd)
                                onJumpToOrderDesk()
                            },
                            modifier = Modifier.fillMaxWidth(),
                            testTag = "prefill_order_from_planner"
                        )
                    }
                }
            }

            // 4. Landing Builder
            3 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("Instant Offer Landing Page Builder", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = offer, onValueChange = { offer = it }, label = { Text("Offer Headline") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = niche, onValueChange = { niche = it }, label = { Text("Industry / Niche") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = geo, onValueChange = { geo = it }, label = { Text("City / Market") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(10.dp))
                        GradientActionButton(
                            text = "Build & Save Landing Page",
                            onClick = {
                                viewModel.generateLandingPage(offer, niche, geo) { doc ->
                                    previewDoc = doc
                                }
                            },
                            modifier = Modifier.fillMaxWidth(),
                            testTag = "build_landing_page_button"
                        )
                    }
                }

                items(landingPages, key = { it.slug }) { doc ->
                    GlassCard {
                        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(doc.title, style = MaterialTheme.typography.titleMedium)
                                Text("/${doc.slug} · ${doc.niche}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                            }
                            OutlinedButton(onClick = { previewDoc = doc }) {
                                Icon(Icons.Default.OpenInBrowser, contentDescription = null, modifier = Modifier.size(16.dp))
                                Spacer(Modifier.width(6.dp))
                                Text("Preview")
                            }
                        }
                    }
                }
            }

            // 5. Client Vault
            4 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                if (vaultEntries.isEmpty()) {
                    item {
                        GlassCard {
                            Text("Client Vault is empty", style = MaterialTheme.typography.titleMedium)
                            Text("Generate an Ad Pack or use Doc Analyzer and tap Save to Vault.", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                        }
                    }
                } else {
                    items(vaultEntries, key = { it.key }) { item ->
                        GlassCard {
                            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(item.category.uppercase(), style = MaterialTheme.typography.labelSmall, color = extras.accent)
                                    Text(item.title, style = MaterialTheme.typography.titleMedium)
                                }
                                IconButton(onClick = { viewModel.deleteVaultEntry(item.key) }) {
                                    Icon(Icons.Default.DeleteOutline, contentDescription = "Delete Vault Item", tint = extras.danger)
                                }
                            }
                            Spacer(Modifier.height(6.dp))
                            Text(item.contentJson, style = MaterialTheme.typography.bodySmall, maxLines = 6, overflow = TextOverflow.Ellipsis)
                        }
                    }
                }
            }
        }
    }

    val activePreview = previewDoc
    if (activePreview != null) {
        Dialog(onDismissRequest = { previewDoc = null }) {
            Surface(
                shape = MaterialTheme.shapes.medium,
                color = MaterialTheme.colorScheme.surface,
                border = BorderStroke(1.dp, extras.accent.copy(alpha = 0.4f)),
                modifier = Modifier.fillMaxWidth().height(520.dp)
            ) {
                Column(modifier = Modifier.fillMaxSize()) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 10.dp),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(activePreview.title, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                        TextButton(onClick = { previewDoc = null }) { Text("Close") }
                    }
                    HorizontalDivider()
                    AndroidView(
                        factory = { ctx ->
                            WebView(ctx).apply {
                                settings.javaScriptEnabled = false
                                settings.allowFileAccess = false
                                loadDataWithBaseURL(null, activePreview.html, "text/html", "utf-8", null)
                            }
                        },
                        update = { webView ->
                            webView.loadDataWithBaseURL(null, activePreview.html, "text/html", "utf-8", null)
                        },
                        modifier = Modifier.fillMaxSize()
                    )
                }
            }
        }
    }
}
