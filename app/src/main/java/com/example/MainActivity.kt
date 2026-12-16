package com.example

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.example.data.ai.configureAppCheck
import com.example.ui.navigation.AppNavigation
import com.example.ui.theme.FreakinAdsTheme
import com.example.ui.viewmodel.MainViewModel

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        // Configure Firebase App Check BEFORE setContent / ViewModels instantiate Firebase.ai
        configureAppCheck(this, intent)

        setContent {
            val viewModel: MainViewModel = viewModel()
            val brand by viewModel.brand.collectAsStateWithLifecycle()

            FreakinAdsTheme(brand = brand) {
                AppNavigation(viewModel = viewModel)
            }
        }
    }
}
