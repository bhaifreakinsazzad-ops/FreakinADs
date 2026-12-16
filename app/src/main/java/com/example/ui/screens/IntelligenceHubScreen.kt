package com.example.ui.screens

import android.Manifest
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.media.MediaRecorder
import android.net.Uri
import android.os.Build
import android.provider.OpenableColumns
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.BorderStroke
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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.AttachFile
import androidx.compose.material.icons.filled.AudioFile
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material.icons.filled.PhotoLibrary
import androidx.compose.material.icons.filled.Stop
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.ScrollableTabRow
import androidx.compose.material3.Surface
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.data.model.AdDecisionResult
import com.example.data.model.AiUiState
import com.example.ui.components.AiErrorBanner
import com.example.ui.components.GlassCard
import com.example.ui.components.GradientActionButton
import com.example.ui.components.decodeBitmapFromUri
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel
import java.io.File

@Composable
fun IntelligenceHubScreen(
    viewModel: MainViewModel,
    onSendVoiceBriefToOrder: (String) -> Unit,
    onBack: () -> Unit
) {
    BackHandler(onBack = onBack)
    val extras = LocalBrandExtras.current
    val context = LocalContext.current

    val decisionState by viewModel.decisionState.collectAsStateWithLifecycle()
    val docAnalyzeState by viewModel.docAnalyzeState.collectAsStateWithLifecycle()
    val transcribeState by viewModel.transcribeState.collectAsStateWithLifecycle()
    val chatMessages by viewModel.chatMessages.collectAsStateWithLifecycle()
    val chatBusy by viewModel.chatBusy.collectAsStateWithLifecycle()
    val chatError by viewModel.chatError.collectAsStateWithLifecycle()

    var selectedTab by remember { mutableIntStateOf(0) }
    val tabs = listOf("Ad Scorer", "Doc Analyzer", "Strategist Chat", "Voice Brief")

    // Ad Scorer fields
    var draftName by remember { mutableStateOf("Dhaka Dental Smile Offer Q2") }
    var draftPlatform by remember { mutableStateOf("facebook") }
    var draftObjective by remember { mutableStateOf("Leads & Appointments") }
    var draftBudget by remember { mutableStateOf("65") }
    var draftHeadline by remember { mutableStateOf("Free 3D Smile Scan + $500 Credit") }
    var draftCopy by remember { mutableStateOf("Book your smile consultation in 60 seconds. Limited spots this week!") }
    var draftOffer by remember { mutableStateOf("Free Consultation") }
    var draftAudience by remember { mutableStateOf("Adults 25-54 within 15mi") }
    var draftBitmap by remember { mutableStateOf<Bitmap?>(null) }

    val scorerImagePicker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) draftBitmap = decodeBitmapFromUri(context, uri)
    }

    // Doc Analyzer fields
    var docBytes by remember { mutableStateOf<ByteArray?>(null) }
    var docMime by remember { mutableStateOf("text/plain") }
    var docName by remember { mutableStateOf("") }
    var docMode by remember { mutableStateOf("extract_brief") }
    var docQuestion by remember { mutableStateOf("") }
    var docPastedText by remember { mutableStateOf("") }

    val docFilePicker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri: Uri? ->
        if (uri != null) {
            runCatching {
                docMime = context.contentResolver.getType(uri) ?: "application/pdf"
                docName = queryDisplayName(context, uri) ?: "document"
                docBytes = context.contentResolver.openInputStream(uri)?.use { it.readBytes() }
            }
        }
    }
    val docImagePicker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri: Uri? ->
        if (uri != null) {
            runCatching {
                docMime = context.contentResolver.getType(uri) ?: "image/jpeg"
                docName = queryDisplayName(context, uri) ?: "creative.jpg"
                docBytes = context.contentResolver.openInputStream(uri)?.use { it.readBytes() }
            }
        }
    }

    // Strategist chat input
    var chatInput by remember { mutableStateOf("") }

    // Voice Brief recorder state
    var isRecording by remember { mutableStateOf(false) }
    var recorder by remember { mutableStateOf<MediaRecorder?>(null) }
    var recordedFile by remember { mutableStateOf<File?>(null) }

    fun startRecording() {
        runCatching {
            val outFile = File(context.cacheDir, "voice_brief_${System.currentTimeMillis()}.m4a")
            val mr = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                MediaRecorder(context)
            } else {
                @Suppress("DEPRECATION")
                MediaRecorder()
            }
            mr.setAudioSource(MediaRecorder.AudioSource.MIC)
            mr.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
            mr.setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
            mr.setAudioSamplingRate(16000)
            mr.setOutputFile(outFile.absolutePath)
            mr.prepare()
            mr.start()
            recorder = mr
            recordedFile = outFile
            isRecording = true
        }.onFailure {
            viewModel.showToast("Microphone unavailable: ${it.localizedMessage}")
        }
    }

    fun stopAndTranscribe() {
        val mr = recorder
        val file = recordedFile
        recorder = null
        isRecording = false
        runCatching {
            mr?.stop()
            mr?.release()
            if (file != null && file.exists() && file.length() > 0) {
                viewModel.transcribeAudio(file.readBytes(), "audio/mp4")
            }
        }.onFailure {
            runCatching { mr?.release() }
            viewModel.showToast("Recording stop failed")
        }
    }

    DisposableEffect(Unit) {
        onDispose {
            runCatching {
                recorder?.stop()
                recorder?.release()
            }
        }
    }

    val micPermissionLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) startRecording() else viewModel.showToast("Microphone permission is needed to record voice briefs")
    }

    val audioFilePicker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri: Uri? ->
        if (uri != null) {
            runCatching {
                val mime = context.contentResolver.getType(uri) ?: "audio/mp4"
                val bytes = context.contentResolver.openInputStream(uri)?.use { it.readBytes() }
                if (bytes != null && bytes.isNotEmpty()) {
                    viewModel.transcribeAudio(bytes, mime)
                }
            }
        }
    }

    Column(modifier = Modifier.fillMaxSize()) {
        Surface(color = extras.sidebar) {
            Column {
                Row(
                    modifier = Modifier.fillMaxWidth().padding(top = 8.dp, start = 4.dp, end = 16.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    IconButton(onClick = onBack, modifier = Modifier.testTag("intel_back_button")) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back")
                    }
                    Column {
                        Text("Ad Intelligence Hub", style = MaterialTheme.typography.headlineMedium)
                        Text("Gemini 4 Hydrogen · Multimodal Scorer, Docs, Chat & Voice", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                    }
                }
                ScrollableTabRow(selectedTabIndex = selectedTab, containerColor = extras.sidebar, edgePadding = 12.dp) {
                    tabs.forEachIndexed { idx, t ->
                        Tab(selected = selectedTab == idx, onClick = { selectedTab = idx }, text = { Text(t) })
                    }
                }
            }
        }

        when (selectedTab) {
            // 0: Ad Scorer & Policy Check
            0 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard {
                        Text("Ad Draft & Creative Policy Check", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = draftName, onValueChange = { draftName = it }, label = { Text("Campaign Name") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                            listOf("facebook", "google", "tiktok", "linkedin").forEach { pl ->
                                FilterChip(selected = draftPlatform == pl, onClick = { draftPlatform = pl }, label = { Text(pl.uppercase()) })
                            }
                        }
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = draftHeadline, onValueChange = { draftHeadline = it }, label = { Text("Ad Headline") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = draftCopy, onValueChange = { draftCopy = it }, label = { Text("Ad Primary Copy") }, modifier = Modifier.fillMaxWidth(), minLines = 2)
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            OutlinedTextField(value = draftOffer, onValueChange = { draftOffer = it }, label = { Text("Offer") }, modifier = Modifier.weight(1f))
                            OutlinedTextField(value = draftBudget, onValueChange = { draftBudget = it }, label = { Text("Daily $") }, modifier = Modifier.weight(0.6f))
                        }
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = draftAudience, onValueChange = { draftAudience = it }, label = { Text("Target Audience") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                            OutlinedButton(
                                onClick = { scorerImagePicker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.PhotoLibrary, contentDescription = null, modifier = Modifier.size(16.dp))
                                Spacer(Modifier.width(6.dp))
                                Text(if (draftBitmap == null) "Attach Creative" else "Creative Ready ✓")
                            }
                            GradientActionButton(
                                text = if (decisionState is AiUiState.Loading) "Scoring..." else "Score Ad",
                                enabled = decisionState !is AiUiState.Loading,
                                onClick = {
                                    viewModel.scoreAdDraft(
                                        draftName, draftPlatform, draftObjective,
                                        draftBudget.toDoubleOrNull() ?: 50.0,
                                        draftHeadline, draftCopy, draftOffer, draftAudience, draftBitmap
                                    )
                                },
                                modifier = Modifier.weight(1f),
                                testTag = "score_ad_button"
                            )
                        }
                    }
                }

                when (val s = decisionState) {
                    is AiUiState.Loading -> item {
                        GlassCard {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                                Text("Evaluating policy compliance & creative strength...")
                            }
                        }
                    }
                    is AiUiState.Error -> item { AiErrorBanner(s.message) }
                    is AiUiState.Success<AdDecisionResult> -> item {
                        val r = s.data
                        GlassCard(highlightBorder = true) {
                            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                                Text(
                                    if (r.policyCompliant) "Policy Compliant ✓" else "Policy Risk Detected",
                                    style = MaterialTheme.typography.titleMedium,
                                    color = if (r.policyCompliant) extras.emerald else extras.danger
                                )
                                Text("${r.creativeStrengthScore}/100", style = MaterialTheme.typography.titleLarge.copy(fontFamily = MonoFontFamily), color = extras.accent)
                            }
                            Spacer(Modifier.height(6.dp))
                            LinearProgressIndicator(
                                progress = { (r.creativeStrengthScore / 100f).coerceIn(0f, 1f) },
                                modifier = Modifier.fillMaxWidth().height(8.dp).clip(RoundedCornerShape(4.dp)),
                                color = extras.accent
                            )
                            Spacer(Modifier.height(8.dp))
                            Text("Readiness: ${if (r.launchReady) "Launch Ready" else "Needs Edits"} · ${r.recommendedChannel.uppercase()} (${r.funnelStage})", style = MaterialTheme.typography.bodySmall, color = extras.primary)
                            Spacer(Modifier.height(4.dp))
                            Text(r.policyReason, style = MaterialTheme.typography.bodySmall)
                            Text(r.launchReason, style = MaterialTheme.typography.bodySmall, color = extras.muted)
                            Spacer(Modifier.height(8.dp))
                            r.improvementTips.forEach { tip ->
                                Text("• $tip", style = MaterialTheme.typography.bodySmall)
                            }
                        }
                    }
                    else -> {}
                }
            }

            // 1: Brief & Doc Analyzer
            1 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard {
                        Text("Analyze Client Brief, PDF, CSV or Creative Image", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                            OutlinedButton(
                                onClick = { docFilePicker.launch(arrayOf("application/pdf", "text/plain", "text/csv", "image/*")) },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.AttachFile, contentDescription = null, modifier = Modifier.size(16.dp))
                                Spacer(Modifier.width(4.dp))
                                Text("Pick PDF/TXT")
                            }
                            OutlinedButton(
                                onClick = { docImagePicker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.PhotoLibrary, contentDescription = null, modifier = Modifier.size(16.dp))
                                Spacer(Modifier.width(4.dp))
                                Text("Pick Image")
                            }
                        }
                        if (docName.isNotBlank()) {
                            Spacer(Modifier.height(6.dp))
                            Text("Attached: $docName ($docMime)", style = MaterialTheme.typography.bodySmall, color = extras.emerald)
                        }
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                            listOf("extract_brief" to "Extract Ad Brief", "summarize" to "Summarize", "qa" to "Custom Q&A").forEach { (m, label) ->
                                FilterChip(selected = docMode == m, onClick = { docMode = m }, label = { Text(label) })
                            }
                        }
                        if (docMode == "qa") {
                            Spacer(Modifier.height(8.dp))
                            OutlinedTextField(value = docQuestion, onValueChange = { docQuestion = it }, label = { Text("Your question about the doc") }, modifier = Modifier.fillMaxWidth())
                        }
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(
                            value = docPastedText,
                            onValueChange = { docPastedText = it },
                            label = { Text("Or paste client brief / offer notes") },
                            modifier = Modifier.fillMaxWidth(),
                            minLines = 3
                        )
                        Spacer(Modifier.height(10.dp))
                        GradientActionButton(
                            text = if (docAnalyzeState is AiUiState.Loading || docAnalyzeState is AiUiState.Streaming) "Analyzing..." else "Analyze with Gemini",
                            enabled = (docBytes != null || docPastedText.isNotBlank()) && docAnalyzeState !is AiUiState.Loading,
                            onClick = { viewModel.analyzeDocument(docBytes, docMime, docName, docMode, docQuestion, docPastedText) },
                            modifier = Modifier.fillMaxWidth(),
                            testTag = "analyze_doc_button"
                        )
                    }
                }

                when (val s = docAnalyzeState) {
                    is AiUiState.Loading -> item {
                        GlassCard {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                                Text("Reading document...")
                            }
                        }
                    }
                    is AiUiState.Streaming -> item {
                        GlassCard(highlightBorder = true) {
                            Text(s.partialText, style = MaterialTheme.typography.bodyMedium)
                        }
                    }
                    is AiUiState.Success -> item {
                        GlassCard(highlightBorder = true) {
                            Text(s.data, style = MaterialTheme.typography.bodyMedium)
                            Spacer(Modifier.height(10.dp))
                            OutlinedButton(onClick = { viewModel.saveToVault("doc_brief", docName.ifBlank { "Analyzed Brief" }, s.data) }) {
                                Text("Save Analysis to Vault")
                            }
                        }
                    }
                    is AiUiState.Error -> item { AiErrorBanner(s.message) }
                    else -> {}
                }
            }

            // 2: Streaming Ad Strategist Chat
            2 -> Column(modifier = Modifier.fillMaxSize()) {
                LazyColumn(
                    modifier = Modifier.weight(1f).fillMaxWidth(),
                    contentPadding = PaddingValues(16.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    item {
                        Row(
                            modifier = Modifier.horizontalScroll(rememberScrollState()),
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            listOf(
                                "How do I scale Meta ROAS above 6x?",
                                "Suggest a ৳30,000 BDT Dhaka Google+Meta split",
                                "Write 3 TikTok hooks for dental implants"
                            ).forEach { prompt ->
                                Surface(
                                    onClick = { if (!chatBusy) viewModel.sendStrategistMessage(prompt) },
                                    shape = RoundedCornerShape(999.dp),
                                    color = extras.primary.copy(alpha = 0.14f),
                                    border = BorderStroke(1.dp, extras.primary.copy(alpha = 0.35f))
                                ) {
                                    Text(prompt, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp))
                                }
                            }
                        }
                    }
                    items(chatMessages, key = { it.id }) { msg ->
                        val isUser = msg.role == "user"
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = if (isUser) Arrangement.End else Arrangement.Start
                        ) {
                            Surface(
                                shape = RoundedCornerShape(14.dp),
                                color = if (isUser) extras.primary.copy(alpha = 0.25f) else MaterialTheme.colorScheme.surface,
                                border = BorderStroke(1.dp, if (isUser) extras.primary else MaterialTheme.colorScheme.outline),
                                modifier = Modifier.fillMaxWidth(0.88f)
                            ) {
                                Column(modifier = Modifier.padding(12.dp)) {
                                    Text(
                                        if (isUser) "YOU" else "STRATEGIST AI",
                                        style = MaterialTheme.typography.labelSmall,
                                        color = if (isUser) extras.accent else extras.emerald
                                    )
                                    Spacer(Modifier.height(4.dp))
                                    Text(msg.text.ifBlank { "Thinking..." }, style = MaterialTheme.typography.bodyMedium)
                                }
                            }
                        }
                    }
                    if (chatError != null) {
                        item { AiErrorBanner(chatError ?: "") }
                    }
                }
                Surface(color = extras.sidebar) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        OutlinedTextField(
                            value = chatInput,
                            onValueChange = { chatInput = it },
                            placeholder = { Text("Ask Ad Strategist...") },
                            modifier = Modifier.weight(1f).testTag("strategist_chat_input"),
                            maxLines = 3
                        )
                        IconButton(
                            onClick = {
                                val text = chatInput
                                chatInput = ""
                                viewModel.sendStrategistMessage(text)
                            },
                            enabled = !chatBusy && chatInput.isNotBlank(),
                            modifier = Modifier.testTag("strategist_send_button")
                        ) {
                            Icon(Icons.AutoMirrored.Filled.Send, contentDescription = "Send Message", tint = extras.accent)
                        }
                    }
                }
            }

            // 3: Voice Brief Transcriber
            3 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("Voice Client Brief Transcriber", style = MaterialTheme.typography.titleMedium)
                        Text(
                            "Record a live English/Banglish voice memo or upload an audio clip to turn it into an actionable ad brief.",
                            style = MaterialTheme.typography.bodySmall,
                            color = extras.muted
                        )
                        Spacer(Modifier.height(12.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                            Button(
                                onClick = {
                                    if (isRecording) {
                                        stopAndTranscribe()
                                    } else {
                                        val granted = ContextCompat.checkSelfPermission(context, Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED
                                        if (granted) startRecording() else micPermissionLauncher.launch(Manifest.permission.RECORD_AUDIO)
                                    }
                                },
                                colors = ButtonDefaults.buttonColors(
                                    containerColor = if (isRecording) extras.danger else extras.primary
                                ),
                                modifier = Modifier.weight(1f).testTag("record_voice_button")
                            ) {
                                Icon(if (isRecording) Icons.Default.Stop else Icons.Default.Mic, contentDescription = null)
                                Spacer(Modifier.width(6.dp))
                                Text(if (isRecording) "Stop & Transcribe" else "Record Mic")
                            }
                            OutlinedButton(
                                onClick = { audioFilePicker.launch(arrayOf("audio/*")) },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.AudioFile, contentDescription = null)
                                Spacer(Modifier.width(6.dp))
                                Text("Upload Audio")
                            }
                        }
                    }
                }

                when (val s = transcribeState) {
                    is AiUiState.Loading -> item {
                        GlassCard {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                                Text("Transcribing audio & extracting campaign brief...")
                            }
                        }
                    }
                    is AiUiState.Streaming -> item {
                        GlassCard { Text(s.partialText, style = MaterialTheme.typography.bodyMedium) }
                    }
                    is AiUiState.Success -> item {
                        GlassCard(highlightBorder = true) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                Icon(Icons.Default.CheckCircle, contentDescription = null, tint = extras.emerald, modifier = Modifier.size(18.dp))
                                Text("Transcribed Ad Brief", style = MaterialTheme.typography.titleMedium)
                            }
                            Spacer(Modifier.height(8.dp))
                            Text(s.data, style = MaterialTheme.typography.bodyMedium)
                            Spacer(Modifier.height(10.dp))
                            GradientActionButton(
                                text = "Send Brief to Order Desk",
                                onClick = { onSendVoiceBriefToOrder(s.data) },
                                modifier = Modifier.fillMaxWidth()
                            )
                        }
                    }
                    is AiUiState.Error -> item { AiErrorBanner(s.message) }
                    else -> {}
                }
            }
        }
    }
}

private fun queryDisplayName(context: android.content.Context, uri: Uri): String? {
    return context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { cursor ->
        if (cursor.moveToFirst()) cursor.getString(0) else null
    }
}
