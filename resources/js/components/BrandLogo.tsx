interface BrandLogoProps {
    className?: string;
}

export default function BrandLogo({ className = 'h-7 w-auto' }: BrandLogoProps) {
    return (
        <span className="inline-flex shrink-0 items-center">
            <img src="/logo.webp" alt="RAF Downloader" className={`logo-light ${className}`} />
            <img src="/logo-dark.webp" alt="RAF Downloader" className={`logo-dark ${className}`} />
        </span>
    );
}
