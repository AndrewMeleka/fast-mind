cask "fastmind" do
  version "0.1.0"

  on_macos do
    on_intel do
      url "https://github.com/AndrewMeleka/fastmind/releases/download/v#{version}/fastmind_#{version}_darwin_amd64.tar.gz"
      sha256 "2869fcfd85e7bbf0aa531a15a2c641b71879d9cc774ff1caa0f38647b83aa21f"
    end
    on_arm do
      url "https://github.com/AndrewMeleka/fastmind/releases/download/v#{version}/fastmind_#{version}_darwin_arm64.tar.gz"
      sha256 "1b71a10caa056a2277c991230f201eb69ffc52bfa9d6d823330459375f0c9d6a"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/AndrewMeleka/fastmind/releases/download/v#{version}/fastmind_#{version}_linux_amd64.tar.gz"
      sha256 "a6613988f09577049ea900890fd3ce77ea7e734173294393230645246a4b47f1"
    end
    on_arm do
      url "https://github.com/AndrewMeleka/fastmind/releases/download/v#{version}/fastmind_#{version}_linux_arm64.tar.gz"
      sha256 "5d8b3426c2b23ecec2723da6a5d20d1ad794d2747367c00a680f77bc77c61a47"
    end
  end

  name "fastmind"
  desc "Terminal chat client for Ollama"
  homepage "https://github.com/AndrewMeleka/fastmind"

  binary "fastmind"
end
